package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"zemperlead/models"
	"zemperlead/services"
	"zemperlead/tenants"
	"zemperlead/tests"
)

const centralHost = "http://example.com"

// superadmin signs in on the central site.
func superadmin(t *testing.T, client *laraveltest.Client) *laraveltest.Client {
	t.Helper()

	// A test may ask for the superadmin more than once.
	if _, err := model.Query[models.User]().WhereEq("email", "root@example.com").First(client.Context()); err != nil {
		tests.UserIn(t, client.Context(), "root@example.com", nil)
	}

	return tests.LogIn(t, client, "example.com", "root@example.com")
}

func tenantForm(name, slug, email, password string) url.Values {
	return url.Values{"name": {name}, "slug": {slug}, "admin_email": {email}, "admin_password": {password}}
}

func tenantCount(t *testing.T, client *laraveltest.Client) int {
	t.Helper()

	count, err := model.Query[models.Tenant]().Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return count
}

func TestTenantsPanelIsOnlyForTheCentralSite(t *testing.T) {
	client := tests.New(t)
	sol := tests.Tenant(t, client, "sol")
	ctx := tests.InTenant(t, client, sol)
	tests.UserIn(t, ctx, "ana@sol.test", nil)

	superadmin(t, client).Get(centralHost + "/tenants").AssertOK()
	client.NewBrowser().WithoutRedirects().Get(centralHost + "/tenants").AssertStatus(302)

	inTenant := tests.LogIn(t, client, "sol.example.com", "ana@sol.test")
	inTenant.Get(solHost + "/tenants").AssertStatus(404)
	inTenant.WithoutRedirects().Post(solHost+"/tenants", tenantForm("Otra", "otra", "x@otra.test", "secreto123")).AssertStatus(404)
}

func TestSuperadminCreatesATenant(t *testing.T) {
	client := tests.New(t)
	dropTenantOnCleanup(t, client, "tenant_test_acme")

	form := tenantForm("Condominio Acme", "acme", "ana@acme.test", "secreto123")
	form.Set("admin_name", "Ana Acme")
	superadmin(t, client).WithoutRedirects().Post(centralHost+"/tenants", form).AssertStatus(302)

	tenant, err := model.Query[models.Tenant]().WhereEq("slug", "acme").First(client.Context())
	if err != nil || tenant.Name != "Condominio Acme" || !tenant.Active {
		t.Fatalf("the tenant wasn't registered: %+v (%v)", tenant, err)
	}

	admin := client.NewBrowser()
	admin.Post("http://acme.example.com/auth/login", credentials("ana@acme.test", "secreto123")).AssertAuthenticated()
	admin.Get("http://acme.example.com/dashboard").
		AssertOK().
		AssertProp("auth.user.name", "Ana Acme").
		AssertProp("menu.0.label", "Dashboard").
		AssertProp("menu.1.label", "Administración").
		AssertProp("menu.1.children.0.label", "Usuarios").
		AssertProp("menu.1.children.1.label", "Roles").
		AssertProp("menu.1.children.2.label", "Menú")
	admin.Get("http://acme.example.com/menu").AssertOK()
	admin.Get("http://acme.example.com/roles").AssertOK()
}

func TestATenantFormIsValidated(t *testing.T) {
	client := tests.New(t)
	tests.Tenant(t, client, "sol")
	panel := superadmin(t, client)
	manager := services.From(client.Context()).Tenancy

	cases := []struct {
		name  string
		form  url.Values
		field string
	}{
		{"empty name", tenantForm("", "acme", "a@acme.test", "secreto123"), "name"},
		{"blank name", tenantForm("   ", "acme", "a@acme.test", "secreto123"), "name"},
		{"uppercase slug", tenantForm("Acme", "Acme", "a@acme.test", "secreto123"), "slug"},
		{"slug with spaces", tenantForm("Acme", "a cme", "a@acme.test", "secreto123"), "slug"},
		{"slug starting with a dash", tenantForm("Acme", "-acme", "a@acme.test", "secreto123"), "slug"},
		{"slug too short", tenantForm("Acme", "a", "a@acme.test", "secreto123"), "slug"},
		{"slug with dots", tenantForm("Acme", "ac.me", "a@acme.test", "secreto123"), "slug"},
		{"slug in use", tenantForm("Otra Sol", "sol", "a@acme.test", "secreto123"), "slug"},
		{"empty email", tenantForm("Acme", "acme", "", "secreto123"), "admin_email"},
		{"invalid email", tenantForm("Acme", "acme", "no-es-correo", "secreto123"), "admin_email"},
		{"short password", tenantForm("Acme", "acme", "a@acme.test", "corta"), "admin_password"},
		{"empty password", tenantForm("Acme", "acme", "a@acme.test", ""), "admin_password"},
	}
	for _, c := range cases {
		panel.From("/tenants/create").Post(centralHost+"/tenants", c.form).AssertRedirectBackWithErrors(c.field)

		if tenantCount(t, client) != 1 {
			t.Fatalf("%s: an invalid form must not register a tenant", c.name)
		}
	}

	exists, err := manager.DatabaseExists(client.Context(), manager.DatabaseName("acme"))
	if err != nil || exists {
		t.Fatalf("an invalid form must not create a database (%v)", err)
	}
}

func TestTenantsAreRolledBackWhenTheAdminCannotBeCreated(t *testing.T) {
	client := tests.New(t)
	dropTenantOnCleanup(t, client, "tenant_test_acme")
	manager := services.From(client.Context()).Tenancy

	tooLong := strings.Repeat("a", 300) + "@acme.test"
	_, err := tenants.Register(client.Context(), manager, tenants.NewTenant{
		Name: "Acme", Slug: "acme", AdminEmail: tooLong, AdminPassword: "secreto123",
	})
	if err == nil {
		t.Fatal("an email that doesn't fit must fail")
	}

	if tenantCount(t, client) != 0 {
		t.Fatal("a failed registration must not leave the tenant registered")
	}
	if exists, _ := manager.DatabaseExists(client.Context(), manager.DatabaseName("acme")); exists {
		t.Fatal("a failed registration must not leave its database")
	}
}

func TestSuperadminCanDeactivateATenant(t *testing.T) {
	client := tests.New(t)
	sol := tests.Tenant(t, client, "sol")
	panel := superadmin(t, client).WithoutRedirects()
	path := fmt.Sprintf("%s/tenants/%d", centralHost, sol.ID)

	client.NewBrowser().Get(solHost + "/auth/login").AssertOK()

	panel.Put(path, url.Values{"name": {"Sol Renombrada"}}).AssertStatus(302)
	if got, _ := model.Query[models.Tenant]().WhereEq("slug", "sol").First(client.Context()); got.Active || got.Name != "Sol Renombrada" {
		t.Fatalf("saving without active deactivates the tenant: %+v", got)
	}
	client.NewBrowser().Get(solHost + "/auth/login").AssertStatus(404)

	panel.Put(path, url.Values{"name": {"Sol Renombrada"}, "active": {"1"}, "slug": {"otro"}}).AssertStatus(302)
	got, _ := model.Query[models.Tenant]().WhereEq("slug", "sol").First(client.Context())
	if !got.Active || got.Slug != "sol" || got.Database != sol.Database {
		t.Fatalf("reactivating keeps the slug and database: %+v", got)
	}
	client.NewBrowser().Get(solHost + "/auth/login").AssertOK()

	panel.From("/tenants").Put(path, url.Values{"name": {""}, "active": {"1"}}).AssertRedirectBackWithErrors("name")
}

func TestTenantsPagesRender(t *testing.T) {
	client := tests.New(t)
	sol := tests.Tenant(t, client, "sol")
	panel := superadmin(t, client)

	panel.Get(centralHost+"/tenants").AssertOK().AssertInertia("Tenants/Index").AssertProp("tenants.0.slug", "sol")
	panel.Get(centralHost + "/tenants/create").AssertOK().AssertInertia("Tenants/Create")
	panel.Get(fmt.Sprintf("%s/tenants/%d/edit", centralHost, sol.ID)).AssertOK().AssertInertia("Tenants/Edit").AssertProp("tenant.name", sol.Name)
}
