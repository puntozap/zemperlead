package feature_test

import (
	"context"
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"zemperlead/models"
	"zemperlead/rbac"
	"zemperlead/tests"
)

const solHost = "http://sol.example.com"

type rolesApp struct {
	client *laraveltest.Client
	sol    models.Tenant
}

func newRolesApp(t *testing.T) rolesApp {
	t.Helper()

	client := tests.New(t)

	return rolesApp{client: client, sol: tests.Tenant(t, client, "sol")}
}

// newBreadApp is newRolesApp with the sample tables a BREAD is built on.
func newBreadApp(t *testing.T) rolesApp {
	t.Helper()

	app := newRolesApp(t)
	tests.SampleTables(t, app.ctx(t))

	return app
}

func (a rolesApp) ctx(t *testing.T) context.Context { return tests.InTenant(t, a.client, a.sol) }

// as signs in a user of sol whose role may do actions on roles.
func (a rolesApp) as(t *testing.T, email string, actions ...rbac.Action) *laraveltest.Client {
	t.Helper()

	ctx := a.ctx(t)
	role := tests.RoleWith(t, ctx, "Rol de "+email, actions...)
	tests.UserIn(t, ctx, email, &role)

	return tests.LogIn(t, a.client, "sol.example.com", email)
}

// asAdmin signs in a user with the protected admin role.
func (a rolesApp) asAdmin(t *testing.T) *laraveltest.Client {
	t.Helper()

	ctx := a.ctx(t)
	admin, err := model.Query[models.Role]().WhereEq("slug", rbac.ProtectedSlug).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	tests.UserIn(t, ctx, "admin@sol.test", &admin)

	return tests.LogIn(t, a.client, "sol.example.com", "admin@sol.test")
}

func (a rolesApp) role(t *testing.T, slug string) models.Role {
	t.Helper()

	role, err := model.Query[models.Role]().WhereEq("slug", slug).First(a.ctx(t))
	if err != nil {
		t.Fatalf("role %q: %v", slug, err)
	}

	return role
}

func (a rolesApp) matrix(t *testing.T, role models.Role) []rbac.Action {
	t.Helper()

	matrix, err := rbac.Matrix(a.ctx(t), role.ID)
	if err != nil {
		t.Fatal(err)
	}

	return matrix["roles"]
}

func TestRolesIndexNeedsBrowse(t *testing.T) {
	app := newRolesApp(t)
	ctx := app.ctx(t)
	tests.UserIn(t, ctx, "sinrol@sol.test", nil)

	app.as(t, "lector@sol.test", rbac.Browse).Get(solHost + "/roles").AssertOK().AssertInertia("Roles/Index")
	app.as(t, "editor@sol.test", rbac.Edit).Get(solHost + "/roles").AssertForbidden()
	tests.LogIn(t, app.client, "sol.example.com", "sinrol@sol.test").Get(solHost + "/roles").AssertForbidden()
	app.client.NewBrowser().WithoutRedirects().Get(solHost + "/roles").AssertStatus(302)
}

func TestRolesAreNotFoundOnTheCentralSite(t *testing.T) {
	client := tests.New(t)
	tests.UserIn(t, client.Context(), "root@example.com", nil)

	tests.LogIn(t, client, "example.com", "root@example.com").Get("http://example.com/roles").AssertStatus(404)
}

func TestRolesCanBeCreated(t *testing.T) {
	app := newRolesApp(t)

	app.as(t, "lector@sol.test", rbac.Browse).Post(solHost+"/roles", url.Values{"name": {"Conserje"}}).AssertForbidden()

	app.as(t, "gestor@sol.test", rbac.Add, rbac.Edit).
		Post(solHost+"/roles", url.Values{"name": {"Conserje Nocturno"}}).
		AssertOK().AssertInertia("Roles/Edit")

	role := app.role(t, "conserje-nocturno")
	if role.Name != "Conserje Nocturno" || len(app.matrix(t, role)) != 0 {
		t.Fatalf("unexpected role or permissions: %+v %v", role, app.matrix(t, role))
	}
}

func TestRoleNamesAreValidated(t *testing.T) {
	app := newRolesApp(t)
	user := app.as(t, "gestor@sol.test", rbac.Add)

	for _, name := range []string{"", "   ", "!!!", "Residente", "residente", "RESIDENTE "} {
		user.From("/roles/create").Post(solHost+"/roles", url.Values{"name": {name}}).AssertRedirectBackWithErrors("name")
	}

	roles, err := model.Query[models.Role]().Get(app.ctx(t))
	if err != nil || len(roles) != 3 {
		t.Fatalf("only the 2 default roles and the manager's should exist, got %d (%v)", len(roles), err)
	}
}

func TestRoleMatrixCanBeUpdated(t *testing.T) {
	app := newRolesApp(t)
	manager := app.as(t, "gestor@sol.test", rbac.Edit)
	role := app.role(t, "residente")
	path := fmt.Sprintf("%s/roles/%d", solHost, role.ID)

	manager.PutJSON(path, map[string]any{"name": "Vecino", "permissions": map[string][]string{"roles": {"browse", "edit"}}}).AssertSuccessful()

	if got := app.matrix(t, role); fmt.Sprint(got) != "[browse edit]" {
		t.Fatalf("want [browse edit], got %v", got)
	}
	if renamed := app.role(t, "residente"); renamed.Name != "Vecino" {
		t.Fatalf("the role wasn't renamed: %+v", renamed)
	}

	manager.PutJSON(path, map[string]any{"name": "Vecino", "permissions": map[string][]string{"roles": {"read"}}}).AssertSuccessful()

	if got := app.matrix(t, role); fmt.Sprint(got) != "[read]" {
		t.Fatalf("actions not sent must be cleared, want [read], got %v", got)
	}

	manager.Get(path+"/edit").AssertOK().AssertInertia("Roles/Edit").AssertProp("matrix.roles", []string{"read"})
}

func TestUpdatingARoleNeedsEdit(t *testing.T) {
	app := newRolesApp(t)
	role := app.role(t, "residente")

	app.as(t, "lector@sol.test", rbac.Browse, rbac.Read).
		PutJSON(fmt.Sprintf("%s/roles/%d", solHost, role.ID), map[string]any{"name": "X", "permissions": map[string][]string{"roles": {"browse"}}}).
		AssertForbidden()

	if len(app.matrix(t, role)) != 0 {
		t.Fatal("a forbidden update must not change the matrix")
	}
}

func TestUnknownResourceOrActionIsRejected(t *testing.T) {
	app := newRolesApp(t)
	manager := app.as(t, "gestor@sol.test", rbac.Edit)
	role := app.role(t, "residente")
	path := fmt.Sprintf("%s/roles/%d", solHost, role.ID)

	manager.PutJSON(path, map[string]any{"name": "Vecino", "permissions": map[string][]string{"nope": {"browse"}}}).AssertStatus(422)
	manager.PutJSON(path, map[string]any{"name": "Vecino", "permissions": map[string][]string{"roles": {"fly"}}}).AssertStatus(422)

	if len(app.matrix(t, role)) != 0 || app.role(t, "residente").Name != "Residente" {
		t.Fatal("a rejected update must change nothing")
	}
}

func TestAdminRoleIsProtected(t *testing.T) {
	app := newRolesApp(t)
	admin := app.asAdmin(t)
	role := app.role(t, rbac.ProtectedSlug)
	path := fmt.Sprintf("%s/roles/%d", solHost, role.ID)

	admin.PutJSON(path, map[string]any{"name": "Otro", "permissions": map[string][]string{"roles": {}}}).AssertForbidden()
	admin.Delete(path).AssertForbidden()

	if got := app.matrix(t, role); len(got) != len(rbac.Actions) {
		t.Fatalf("the admin matrix must stay complete, got %v", got)
	}
	if app.role(t, rbac.ProtectedSlug).Name != "Administrador" {
		t.Fatal("the admin role must keep its name")
	}
}

func TestRoleWithUsersCannotBeDeleted(t *testing.T) {
	app := newRolesApp(t)
	ctx := app.ctx(t)
	role := app.role(t, "residente")
	tests.UserIn(t, ctx, "vecino@sol.test", &role)

	app.as(t, "gestor@sol.test", rbac.Delete).
		From("/roles").Delete(fmt.Sprintf("%s/roles/%d", solHost, role.ID)).
		AssertRedirectBackWithErrors("role")

	app.role(t, "residente")
}

func TestRoleCanBeDeleted(t *testing.T) {
	app := newRolesApp(t)
	role := app.role(t, "residente")

	app.as(t, "gestor@sol.test", rbac.Delete, rbac.Browse).Delete(fmt.Sprintf("%s/roles/%d", solHost, role.ID)).AssertSuccessful()

	exists, err := model.Query[models.Role]().WhereEq("slug", "residente").Exists(app.ctx(t))
	if err != nil || exists {
		t.Fatalf("the role should be gone (exists=%v, err=%v)", exists, err)
	}
	left, err := model.Query[models.Permission]().WhereEq("role_id", role.ID).Count(app.ctx(t))
	if err != nil || left != 0 {
		t.Fatalf("its permissions should be gone, %d left (%v)", left, err)
	}
}

func TestRolesOfAnotherTenantAreNotVisible(t *testing.T) {
	app := newRolesApp(t)
	luna := tests.Tenant(t, app.client, "luna")

	lunaRole := models.Role{Name: "Conserje", Slug: "conserje"}
	if err := model.Create(tests.InTenant(t, app.client, luna), &lunaRole); err != nil {
		t.Fatal(err)
	}
	if lunaRole.ID <= 2 {
		t.Fatalf("the test needs a role ID that sol doesn't have, got %d", lunaRole.ID)
	}

	admin := app.asAdmin(t)

	admin.Get(solHost+"/roles").AssertOK().
		AssertProp("roles.0.slug", "admin").
		AssertProp("roles.1.slug", "residente").
		AssertPropMissing("roles.2")

	admin.Get(fmt.Sprintf("%s/roles/%d/edit", solHost, lunaRole.ID)).AssertStatus(404)
}
