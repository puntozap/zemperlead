package feature_test

import (
	"context"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"zemperlead/menu"
	"zemperlead/models"
	"zemperlead/rbac"
	"zemperlead/tests"
)

type menuApp struct {
	client *laraveltest.Client
	ctx    context.Context
}

func newMenuApp(t *testing.T) menuApp {
	t.Helper()

	client := tests.New(t)
	sol := tests.Tenant(t, client, "sol")

	return menuApp{client: client, ctx: tests.InTenant(t, client, sol)}
}

// visible describes the menu a user sees, such as "Dashboard | Administración[Roles, Menú]".
func (a menuApp) visible(t *testing.T, user models.User) string {
	t.Helper()

	nodes, err := menu.Visible(a.ctx, &user)
	if err != nil {
		t.Fatal(err)
	}

	return describe(nodes)
}

func describe(nodes []menu.Node) string {
	parts := make([]string, 0, len(nodes))
	for _, node := range nodes {
		part := node.Label
		if len(node.Children) > 0 {
			part += "[" + describe(node.Children) + "]"
		}
		parts = append(parts, part)
	}

	return strings.Join(parts, ", ")
}

func (a menuApp) item(t *testing.T, label string) models.MenuItem {
	t.Helper()

	item, err := model.Query[models.MenuItem]().WhereEq("label", label).First(a.ctx)
	if err != nil {
		t.Fatalf("menu item %q: %v", label, err)
	}

	return item
}

func TestTenantsStartWithTheDefaultMenu(t *testing.T) {
	app := newMenuApp(t)
	admin, err := model.Query[models.Role]().WhereEq("slug", rbac.ProtectedSlug).First(app.ctx)
	if err != nil {
		t.Fatal(err)
	}
	user := tests.UserIn(t, app.ctx, "admin@sol.test", &admin)

	if got := app.visible(t, user); got != "Dashboard, Administración[Usuarios, Roles, Menú]" {
		t.Fatalf("unexpected default menu: %s", got)
	}

	nodes, _ := menu.Visible(app.ctx, &user)
	if nodes[0].URL != "/dashboard" || nodes[1].Children[0].URL != "/users" || nodes[1].Children[1].URL != "/roles" || nodes[1].Children[2].URL != "/menu" {
		t.Fatalf("unexpected urls: %+v", nodes)
	}
}

func TestMenuHidesWhatTheRoleCannotBrowse(t *testing.T) {
	app := newMenuApp(t)

	reader := tests.RoleWith(t, app.ctx, "Lector de roles", rbac.Browse)
	editor := tests.RoleWith(t, app.ctx, "Editor de roles", rbac.Edit)
	both := tests.RoleWith(t, app.ctx, "Ambos", rbac.Browse)
	tests.Grant(t, app.ctx, both, "menu", rbac.Browse)

	cases := []struct {
		email string
		role  *models.Role
		want  string
	}{
		{"lector@sol.test", &reader, "Dashboard, Administración[Roles]"},
		{"editor@sol.test", &editor, "Dashboard"},
		{"sinrol@sol.test", nil, "Dashboard"},
		{"ambos@sol.test", &both, "Dashboard, Administración[Roles, Menú]"},
	}
	for _, c := range cases {
		user := tests.UserIn(t, app.ctx, c.email, c.role)
		if got := app.visible(t, user); got != c.want {
			t.Errorf("%s: want %q, got %q", c.email, c.want, got)
		}
	}
}

func TestInactiveItemsAreHidden(t *testing.T) {
	app := newMenuApp(t)
	admin, _ := model.Query[models.Role]().WhereEq("slug", rbac.ProtectedSlug).First(app.ctx)
	user := tests.UserIn(t, app.ctx, "admin@sol.test", &admin)

	roles := app.item(t, "Roles")
	if err := model.Update(app.ctx, &roles, db.Values{"active": false}); err != nil {
		t.Fatal(err)
	}
	if got := app.visible(t, user); got != "Dashboard, Administración[Usuarios, Menú]" {
		t.Fatalf("an inactive item must not show: %s", got)
	}

	group := app.item(t, "Administración")
	if err := model.Update(app.ctx, &group, db.Values{"active": false}); err != nil {
		t.Fatal(err)
	}
	if got := app.visible(t, user); got != "Dashboard" {
		t.Fatalf("an inactive group hides its children too: %s", got)
	}
}

func TestEmptyGroupsAreHidden(t *testing.T) {
	app := newMenuApp(t)
	admin, _ := model.Query[models.Role]().WhereEq("slug", rbac.ProtectedSlug).First(app.ctx)
	user := tests.UserIn(t, app.ctx, "admin@sol.test", &admin)

	empty := models.MenuItem{Label: "Vacío", Icon: "folder", SortOrder: 99, Active: true}
	if err := model.Create(app.ctx, &empty); err != nil {
		t.Fatal(err)
	}

	if got := app.visible(t, user); got != "Dashboard, Administración[Usuarios, Roles, Menú]" {
		t.Fatalf("a group without children must not show: %s", got)
	}
}

func TestCentralMenuIsFixed(t *testing.T) {
	nodes := menu.Central()

	if len(nodes) != 4 || nodes[0].URL != "/dashboard" || nodes[1].Label != "Empresas" || nodes[1].URL != "" || nodes[2].URL != "/database" || nodes[3].URL != "/breads" {
		t.Fatalf("unexpected central menu: %+v", nodes)
	}
	if len(nodes[1].Children) != 2 || nodes[1].Children[0].URL != "/tenants" || nodes[1].Children[1].URL != "/tenants/create" {
		t.Fatalf("Empresas opens a panel with the list and the form: %+v", nodes[1])
	}
	seen := map[int64]bool{}
	for _, node := range append([]menu.Node{nodes[0], nodes[1], nodes[2], nodes[3]}, nodes[1].Children...) {
		if seen[node.ID] {
			t.Fatalf("the sidebar keys its items by id, so ids must differ: %+v", nodes)
		}
		seen[node.ID] = true
	}
}

func TestSeedingTheMenuTwiceChangesNothing(t *testing.T) {
	app := newMenuApp(t)

	if err := menu.SeedDefaults(app.ctx); err != nil {
		t.Fatal(err)
	}

	count, err := model.Query[models.MenuItem]().Count(app.ctx)
	if err != nil || count != 5 {
		t.Fatalf("want 5 items, got %d (%v)", count, err)
	}
}

func TestMenuIsSharedWithPages(t *testing.T) {
	app := newMenuApp(t)
	admin, _ := model.Query[models.Role]().WhereEq("slug", rbac.ProtectedSlug).First(app.ctx)
	tests.UserIn(t, app.ctx, "admin@sol.test", &admin)
	tests.UserIn(t, app.ctx, "sinrol@sol.test", nil)
	tests.UserIn(t, app.client.Context(), "root@example.com", nil)

	tests.LogIn(t, app.client, "sol.example.com", "admin@sol.test").Get(solHost+"/dashboard").
		AssertOK().
		AssertProp("menu.0.label", "Dashboard").
		AssertProp("menu.0.url", "/dashboard").
		AssertProp("menu.0.color", "#4f8cff").
		AssertProp("menu.1.label", "Administración").
		AssertProp("menu.1.children.0.url", "/users").
		AssertProp("menu.1.children.1.url", "/roles").
		AssertProp("menu.1.children.2.url", "/menu")

	tests.LogIn(t, app.client, "sol.example.com", "sinrol@sol.test").Get(solHost+"/dashboard").
		AssertProp("menu.0.label", "Dashboard").
		AssertPropMissing("menu.1")

	tests.LogIn(t, app.client, "example.com", "root@example.com").Get("http://example.com/dashboard").
		AssertProp("menu.0.label", "Dashboard").
		AssertProp("menu.1.label", "Empresas").
		AssertProp("menu.2.url", "/database").
		AssertProp("menu.3.url", "/breads").
		AssertPropMissing("menu.4")

	app.client.NewBrowser().Get("http://example.com/").AssertProp("menu", []menu.Node{})
}

func TestThePageKnowsWhichCompanyItBelongsTo(t *testing.T) {
	app := newMenuApp(t)
	admin, _ := model.Query[models.Role]().WhereEq("slug", rbac.ProtectedSlug).First(app.ctx)
	tests.UserIn(t, app.ctx, "admin@sol.test", &admin)
	tests.UserIn(t, app.client.Context(), "root@example.com", nil)

	tests.LogIn(t, app.client, "sol.example.com", "admin@sol.test").Get(solHost+"/dashboard").
		AssertProp("tenant.slug", "sol").
		AssertProp("tenant.name", "Empresa sol")

	tests.LogIn(t, app.client, "example.com", "root@example.com").Get("http://example.com/dashboard").
		AssertProp("tenant", nil)
}

func TestDefaultMenuItemsHaveTheirOwnColor(t *testing.T) {
	app := newMenuApp(t)
	admin, _ := model.Query[models.Role]().WhereEq("slug", rbac.ProtectedSlug).First(app.ctx)
	user := tests.UserIn(t, app.ctx, "admin@sol.test", &admin)

	nodes, err := menu.Visible(app.ctx, &user)
	if err != nil {
		t.Fatal(err)
	}

	got := []string{nodes[0].Color, nodes[1].Color, nodes[1].Children[0].Color, nodes[1].Children[1].Color, nodes[1].Children[2].Color}
	want := []string{menu.Brand, "#f5a524", "#38bdf8", "#9b7bff", "#2ec4b6"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("colors of Dashboard, Administración, Usuarios, Roles, Menú: want %v, got %v", want, got)
		}
	}

	for _, node := range menu.Central() {
		if node.Color == "" {
			t.Fatalf("every central item needs a color: %+v", node)
		}
	}
}
