package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/model"

	"zemperlead/models"
	"zemperlead/services"
	"zemperlead/tests"
)

func TestAnyoneCanOpenACompany(t *testing.T) {
	client := tests.New(t)
	dropTenantOnCleanup(t, client, "tenant_test_acme")

	visitor := client.NewBrowser()
	visitor.Get(centralHost+"/auth/register").AssertOK().AssertInertia("Auth/Register").AssertProp("central", true)

	form := tenantForm("Condominio Acme", "acme", "ana@acme.test", "secreto123")
	visitor.WithoutRedirects().Post(centralHost+"/auth/register", form).AssertRedirect("http://acme.example.com/auth/login")

	if tenant, err := model.Query[models.Tenant]().WhereEq("slug", "acme").First(client.Context()); err != nil || !tenant.Active {
		t.Fatalf("the company wasn't opened: %+v (%v)", tenant, err)
	}

	admin := client.NewBrowser()
	admin.Post("http://acme.example.com/auth/login", credentials("ana@acme.test", "secreto123")).AssertAuthenticated()
	admin.Get("http://acme.example.com/dashboard").
		AssertOK().
		AssertProp("central", false).
		AssertProp("menu.1.label", "Administración").
		AssertProp("menu.1.children.2.label", "Menú")
}

func TestRegistrationExistsOnlyOnTheCentralSite(t *testing.T) {
	client := tests.New(t)
	tests.Tenant(t, client, "sol")

	client.NewBrowser().Get(solHost + "/auth/register").AssertStatus(404)
	client.NewBrowser().Post(solHost+"/auth/register", tenantForm("Otra", "otra", "a@otra.test", "secreto123")).AssertStatus(404)
}

func TestRegistrationRejectsReservedAndBadSubdomains(t *testing.T) {
	client := tests.New(t)
	visitor := client.NewBrowser()
	manager := services.From(client.Context()).Tenancy

	for _, slug := range []string{"www", "admin", "api", "login", "register", "localhost", "Acme", "a", "ac me"} {
		visitor.From("/auth/register").Post(centralHost+"/auth/register", tenantForm("Acme", slug, "a@acme.test", "secreto123")).AssertRedirectBackWithErrors("slug")

		exists, err := manager.DatabaseExists(client.Context(), manager.DatabaseName(slug))
		if err != nil || exists {
			t.Fatalf("%q: a rejected subdomain must not create a database (%v)", slug, err)
		}
	}

	if tenantCount(t, client) != 0 {
		t.Fatal("a rejected registration must not open a company")
	}
}

func TestRegistrationIsLimitedPerConnection(t *testing.T) {
	client := tests.New(t)
	visitor := client.NewBrowser().WithoutRedirects()

	for i := 1; i <= 3; i++ {
		slug := fmt.Sprintf("acme%d", i)
		dropTenantOnCleanup(t, client, "tenant_test_"+slug)

		visitor.Post(centralHost+"/auth/register", tenantForm("Acme", slug, "a@acme.test", "secreto123")).AssertStatus(302)
	}

	dropTenantOnCleanup(t, client, "tenant_test_acme4")

	fourth := client.NewBrowser().WithoutRedirects()
	fourth.From("/auth/register").Post(centralHost+"/auth/register", tenantForm("Acme", "acme4", "a@acme.test", "secreto123")).AssertRedirectBackWithErrors("slug")

	if tenantCount(t, client) != 3 {
		t.Fatalf("the fourth registration must not open a company, have %d", tenantCount(t, client))
	}
}

func TestTheLoginPageOffersRegistrationOnlyOnTheCentralSite(t *testing.T) {
	client := tests.New(t)
	tests.Tenant(t, client, "sol")

	client.NewBrowser().Get(centralHost+"/auth/login").AssertProp("central", true)
	client.NewBrowser().Get(solHost+"/auth/login").AssertProp("central", false)
}
