package feature_test

import (
	"fmt"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"zemperlead/models"
	"zemperlead/rbac"
	"zemperlead/tests"
)

// as signs in a user of sol whose role may do actions on the menu.
func (a menuApp) as(t *testing.T, email string, actions ...rbac.Action) *laraveltest.Client {
	t.Helper()

	role := tests.RoleFor(t, a.ctx, "Rol de "+email, "menu", actions...)
	tests.UserIn(t, a.ctx, email, &role)

	return tests.LogIn(t, a.client, "sol.example.com", email)
}

func (a menuApp) count(t *testing.T) int {
	t.Helper()

	count, err := model.Query[models.MenuItem]().Count(a.ctx)
	if err != nil {
		t.Fatal(err)
	}

	return count
}

func itemForm(label, icon, itemURL string, extra ...string) url.Values {
	form := url.Values{"label": {label}, "icon": {icon}, "url": {itemURL}, "active": {"1"}}
	for i := 0; i+1 < len(extra); i += 2 {
		form.Set(extra[i], extra[i+1])
	}

	return form
}

func TestMenuEditorNeedsPermissions(t *testing.T) {
	app := newMenuApp(t)
	tests.UserIn(t, app.ctx, "sinrol@sol.test", nil)
	item := app.item(t, "Roles")
	edit := fmt.Sprintf("%s/menu/%d/edit", solHost, item.ID)

	app.as(t, "lector@sol.test", rbac.Browse).Get(solHost + "/menu").AssertOK()
	app.as(t, "editor@sol.test", rbac.Edit).Get(solHost + "/menu").AssertForbidden()
	app.as(t, "lector2@sol.test", rbac.Browse).Get(edit).AssertForbidden()
	app.as(t, "creador@sol.test", rbac.Add).Get(solHost + "/menu/create").AssertOK()
	app.as(t, "lector3@sol.test", rbac.Browse).Get(solHost + "/menu/create").AssertForbidden()
	tests.LogIn(t, app.client, "sol.example.com", "sinrol@sol.test").Get(solHost + "/menu").AssertForbidden()
	app.client.NewBrowser().WithoutRedirects().Get(solHost + "/menu").AssertStatus(302)
}

func TestMenuRoutesAreNotFoundOnTheCentralSite(t *testing.T) {
	client := tests.New(t)
	tests.UserIn(t, client.Context(), "root@example.com", nil)

	tests.LogIn(t, client, "example.com", "root@example.com").Get("http://example.com/menu").AssertStatus(404)
}

func TestMenuItemsCanBeCreated(t *testing.T) {
	app := newMenuApp(t)

	app.as(t, "lector@sol.test", rbac.Browse).WithoutRedirects().Post(solHost+"/menu", itemForm("Residentes", "users", "/residentes")).AssertForbidden()
	if app.count(t) != 5 {
		t.Fatal("a user who can't add must not create items")
	}

	creator := app.as(t, "creador@sol.test", rbac.Add).WithoutRedirects()
	creator.Post(solHost+"/menu", itemForm("Residentes", "users", "/residentes", "resource", "roles")).AssertStatus(302)

	group := app.item(t, "Administración")
	creator.Post(solHost+"/menu", itemForm("Auditoría", "list", "/auditoria", "parent_id", strconv.FormatInt(group.ID, 10))).AssertStatus(302)

	residentes := app.item(t, "Residentes")
	if residentes.SortOrder != 3 || residentes.ParentID != nil || *residentes.URL != "/residentes" || *residentes.Resource != "roles" || !residentes.Active {
		t.Fatalf("a new root item goes last: %+v", residentes)
	}

	auditoria := app.item(t, "Auditoría")
	if auditoria.SortOrder != 4 || auditoria.ParentID == nil || *auditoria.ParentID != group.ID {
		t.Fatalf("a new child goes last in its group: %+v", auditoria)
	}
}

func TestMenuGroupsNeedNoURL(t *testing.T) {
	app := newMenuApp(t)

	app.as(t, "creador@sol.test", rbac.Add).WithoutRedirects().Post(solHost+"/menu", itemForm("Finanzas", "folder", "")).AssertStatus(302)

	if group := app.item(t, "Finanzas"); group.URL != nil {
		t.Fatalf("an empty url makes a group, got %v", *group.URL)
	}
}

func TestMenuItemsAreValidated(t *testing.T) {
	app := newMenuApp(t)
	creator := app.as(t, "creador@sol.test", rbac.Add)
	dashboard := strconv.FormatInt(app.item(t, "Dashboard").ID, 10)
	group := strconv.FormatInt(app.item(t, "Administración").ID, 10)

	cases := []struct {
		name  string
		form  url.Values
		field string
	}{
		{"empty label", itemForm("", "home", "/x"), "label"},
		{"blank label", itemForm("   ", "home", "/x"), "label"},
		{"unknown icon", itemForm("X", "nope", "/x"), "icon"},
		{"absolute url", itemForm("X", "home", "https://example.org"), "url"},
		{"protocol-relative url", itemForm("X", "home", "//example.org"), "url"},
		{"javascript url", itemForm("X", "home", "javascript:alert(1)"), "url"},
		{"url with spaces", itemForm("X", "home", "/a b"), "url"},
		{"url with backslash", itemForm("X", "home", `/a\b`), "url"},
		{"url too long", itemForm("X", "home", "/"+repeat("a", 200)), "url"},
		{"unknown resource", itemForm("X", "home", "/x", "resource", "nope"), "resource"},
		{"parent is a link", itemForm("X", "home", "/x", "parent_id", dashboard), "parent_id"},
		{"parent doesn't exist", itemForm("X", "home", "/x", "parent_id", "9999"), "parent_id"},
		{"child without url", itemForm("X", "home", "", "parent_id", group), "url"},
	}
	for _, c := range cases {
		creator.From("/menu/create").Post(solHost+"/menu", c.form).AssertRedirectBackWithErrors(c.field)
		if app.count(t) != 5 {
			t.Fatalf("%s: an invalid item must not be saved", c.name)
		}
	}
}

func repeat(s string, n int) string {
	out := ""
	for range n {
		out += s
	}

	return out
}

func TestMenuItemsCanBeEdited(t *testing.T) {
	app := newMenuApp(t)
	editor := app.as(t, "editor@sol.test", rbac.Edit).WithoutRedirects()
	roles := app.item(t, "Roles")
	path := fmt.Sprintf("%s/menu/%d", solHost, roles.ID)

	app.as(t, "lector@sol.test", rbac.Browse).WithoutRedirects().Put(path, itemForm("Perfiles", "users", "/roles")).AssertForbidden()

	editor.Put(path, itemForm("Perfiles", "users", "/roles", "resource", "roles", "parent_id", strconv.FormatInt(*roles.ParentID, 10))).AssertStatus(302)
	if got := app.item(t, "Perfiles"); got.Icon != "users" || got.SortOrder != roles.SortOrder {
		t.Fatalf("unexpected edit: %+v", got)
	}

	hidden := itemForm("Perfiles", "users", "/roles", "resource", "roles", "parent_id", strconv.FormatInt(*roles.ParentID, 10))
	hidden.Del("active")
	editor.Put(path, hidden).AssertStatus(302)
	if got := app.item(t, "Perfiles"); got.Active {
		t.Fatal("an item saved without active is hidden")
	}
}

func TestMenuStructureIsKeptToTwoLevels(t *testing.T) {
	app := newMenuApp(t)
	editor := app.as(t, "editor@sol.test", rbac.Edit)
	group := app.item(t, "Administración")
	roles := app.item(t, "Roles")
	dashboard := app.item(t, "Dashboard")
	groupPath := fmt.Sprintf("%s/menu/%d", solHost, group.ID)
	id := func(item models.MenuItem) string { return strconv.FormatInt(item.ID, 10) }

	cases := []struct {
		name  string
		path  string
		form  url.Values
		field string
	}{
		{"a group with children can't become a link", groupPath, itemForm("Administración", "cog", "/x"), "url"},
		{"a group with children can't move inside another", groupPath, itemForm("Administración", "cog", "", "parent_id", id(dashboard)), "parent_id"},
		{"an item can't be its own parent", groupPath, itemForm("Administración", "cog", "", "parent_id", id(group)), "parent_id"},
		{"a child can't be the parent of its group", groupPath, itemForm("Administración", "cog", "", "parent_id", id(roles)), "parent_id"},
	}
	for _, c := range cases {
		editor.From("/menu").Put(c.path, c.form).AssertRedirectBackWithErrors(c.field)
	}

	if got := app.visible(t, adminUser(t, app)); got != "Dashboard, Administración[Usuarios, Roles, Menú]" {
		t.Fatalf("rejected edits must change nothing: %s", got)
	}
}

func adminUser(t *testing.T, app menuApp) models.User {
	t.Helper()

	if user, err := model.Query[models.User]().WhereEq("email", "admin@sol.test").First(app.ctx); err == nil {
		return user
	}

	admin, err := model.Query[models.Role]().WhereEq("slug", rbac.ProtectedSlug).First(app.ctx)
	if err != nil {
		t.Fatal(err)
	}

	return tests.UserIn(t, app.ctx, "admin@sol.test", &admin)
}

func TestMovingAnItemToAnEmptyGroupPutsItFirst(t *testing.T) {
	app := newMenuApp(t)
	editor := app.as(t, "editor@sol.test", rbac.Edit).WithoutRedirects()
	roles := app.item(t, "Roles")

	finanzas := models.MenuItem{Label: "Finanzas", Icon: "folder", SortOrder: 3, Active: true}
	if err := model.Create(app.ctx, &finanzas); err != nil {
		t.Fatal(err)
	}

	editor.Put(fmt.Sprintf("%s/menu/%d", solHost, roles.ID), itemForm("Roles", "shield", "/roles", "resource", "roles", "parent_id", strconv.FormatInt(finanzas.ID, 10))).AssertStatus(302)

	moved := app.item(t, "Roles")
	if moved.ParentID == nil || *moved.ParentID != finanzas.ID || moved.SortOrder != 1 {
		t.Fatalf("moved into an empty group it is first: %+v", moved)
	}
}

func TestMenuItemsCanBeDeleted(t *testing.T) {
	app := newMenuApp(t)
	group := app.item(t, "Administración")
	roles := app.item(t, "Roles")

	app.as(t, "editor@sol.test", rbac.Edit).WithoutRedirects().Delete(fmt.Sprintf("%s/menu/%d", solHost, roles.ID)).AssertForbidden()

	remover := app.as(t, "borrador@sol.test", rbac.Delete).WithoutRedirects()
	remover.Delete(fmt.Sprintf("%s/menu/%d", solHost, roles.ID)).AssertStatus(302)
	if app.count(t) != 4 {
		t.Fatalf("deleting a child removes only it, left %d", app.count(t))
	}
	if _, err := model.Query[models.MenuItem]().WhereEq("id", group.ID).First(app.ctx); err != nil {
		t.Fatalf("its group stays: %v", err)
	}

	remover.Delete(fmt.Sprintf("%s/menu/%d", solHost, group.ID)).AssertStatus(302)
	if app.count(t) != 1 {
		t.Fatalf("deleting a group removes its children, left %d", app.count(t))
	}
}

func TestMenuItemsCanBeReordered(t *testing.T) {
	app := newMenuApp(t)
	editor := app.as(t, "editor@sol.test", rbac.Edit).WithoutRedirects()
	order := func(label string) string { return fmt.Sprintf("%s/menu/%d/order", solHost, app.item(t, label).ID) }
	labels := func() string { return app.visible(t, adminUser(t, app)) }

	app.as(t, "lector@sol.test", rbac.Browse).WithoutRedirects().Put(order("Menú"), url.Values{"direction": {"up"}}).AssertForbidden()

	editor.Put(order("Menú"), url.Values{"direction": {"up"}}).AssertStatus(302)
	if got := labels(); got != "Dashboard, Administración[Usuarios, Menú, Roles]" {
		t.Fatalf("moving Menú up: %s", got)
	}

	editor.Put(order("Menú"), url.Values{"direction": {"up"}}).AssertStatus(302)
	editor.Put(order("Roles"), url.Values{"direction": {"down"}}).AssertStatus(302)
	if got := labels(); got != "Dashboard, Administración[Menú, Usuarios, Roles]" {
		t.Fatalf("the first can't go up and the last can't go down: %s", got)
	}

	editor.Put(order("Administración"), url.Values{"direction": {"up"}}).AssertStatus(302)
	if got := labels(); got != "Administración[Menú, Usuarios, Roles], Dashboard" {
		t.Fatalf("moving a group: %s", got)
	}

	editor.From("/menu").Put(order("Menú"), url.Values{"direction": {"sideways"}}).AssertRedirectBackWithErrors("direction")
}

func TestMenuItemsOfOneTenantAreNotReachableFromAnother(t *testing.T) {
	app := newMenuApp(t)
	luna := tests.Tenant(t, app.client, "luna")
	lunaCtx := tests.InTenant(t, app.client, luna)
	role := tests.RoleFor(t, lunaCtx, "Editor", "menu", rbac.Browse, rbac.Edit, rbac.Delete)
	tests.UserIn(t, lunaCtx, "editor@luna.test", &role)

	extra := models.MenuItem{Label: "Solo de sol", Icon: "home", SortOrder: 9, Active: true}
	if err := model.Create(app.ctx, &extra); err != nil {
		t.Fatal(err)
	}

	editor := tests.LogIn(t, app.client, "luna.example.com", "editor@luna.test")
	path := fmt.Sprintf("http://luna.example.com/menu/%d", extra.ID)
	editor.Get(path + "/edit").AssertStatus(404)
	editor.WithoutRedirects().Delete(path).AssertStatus(404)

	if app.count(t) != 6 {
		t.Fatal("another tenant's menu must stay as it was")
	}
}

func TestMenuPagesRender(t *testing.T) {
	app := newMenuApp(t)
	admin := tests.LogIn(t, app.client, "sol.example.com", adminUser(t, app).Email)
	roles := app.item(t, "Roles")

	admin.Get(solHost+"/menu").AssertOK().AssertInertia("Menu/Index").AssertProp("items.0.label", "Dashboard")
	admin.Get(solHost+"/menu/create").AssertOK().AssertInertia("Menu/Create").AssertProp("groups.0.label", "Administración")
	admin.Get(fmt.Sprintf("%s/menu/%d/edit", solHost, roles.ID)).AssertOK().AssertInertia("Menu/Edit").AssertProp("item.label", "Roles")
}

func TestAnEmptyParentMeansFirstLevel(t *testing.T) {
	app := newMenuApp(t)
	creator := app.as(t, "creador@sol.test", rbac.Add).WithoutRedirects()

	creator.Post(solHost+"/menu", itemForm("Desde formulario", "home", "/a", "parent_id", "")).AssertStatus(302)
	creator.PostJSON(solHost+"/menu", map[string]any{"label": "Desde JSON", "icon": "home", "url": "/b", "parent_id": "", "active": true}).AssertStatus(302)
	creator.PostJSON(solHost+"/menu", map[string]any{"label": "Con null", "icon": "home", "url": "/c", "parent_id": nil, "active": true}).AssertStatus(302)

	for _, label := range []string{"Desde formulario", "Desde JSON", "Con null"} {
		if item := app.item(t, label); item.ParentID != nil {
			t.Fatalf("%s: want first level, got parent %d", label, *item.ParentID)
		}
	}
}

func TestTheFormsCheckboxValueIsAccepted(t *testing.T) {
	app := newMenuApp(t)
	creator := app.as(t, "creador@sol.test", rbac.Add).WithoutRedirects()

	creator.PostJSON(solHost+"/menu", map[string]any{"label": "Marcado", "icon": "home", "url": "/m", "active": "1"}).AssertStatus(302)

	if !app.item(t, "Marcado").Active {
		t.Fatal("a checked box sends \"1\" and must mean active")
	}
}

func TestMenuItemColorsAreStoredAndChecked(t *testing.T) {
	app := newMenuApp(t)
	creator := app.as(t, "creador@sol.test", rbac.Add)

	creator.WithoutRedirects().Post(solHost+"/menu", itemForm("Rojo", "home", "/rojo", "color", "#E11D48")).AssertStatus(302)
	creator.WithoutRedirects().Post(solHost+"/menu", itemForm("Sin color", "home", "/sin-color")).AssertStatus(302)
	if got := app.item(t, "Rojo").Color; got != "#E11D48" {
		t.Fatalf("the color is kept as sent, got %q", got)
	}
	if got := app.item(t, "Sin color").Color; got != "#4f8cff" {
		t.Fatalf("an item with no color gets the default, got %q", got)
	}

	// The color ends up in a style attribute, so anything but #rrggbb must be refused.
	for _, bad := range []string{"red", "#12345", "#1234567", "#gggggg", "4f8cff", "#4f8cff;background:url(x)", "#4f8cff\"", "rgb(1,2,3)"} {
		creator.From("/menu/create").Post(solHost+"/menu", itemForm("Malo", "home", "/malo", "color", bad)).AssertRedirectBackWithErrors("color")
	}
	if app.count(t) != 7 {
		t.Fatalf("a bad color must not save the item, have %d items", app.count(t))
	}

	creator.WithoutRedirects().Post(solHost+"/menu", itemForm("Con espacios", "home", "/espacios", "color", "  #58c26b ")).AssertStatus(302)
	if got := app.item(t, "Con espacios").Color; got != "#58c26b" {
		t.Fatalf("a color is saved without the spaces around it, got %q", got)
	}
}

func TestMenuItemColorsCanBeChanged(t *testing.T) {
	app := newMenuApp(t)
	roles := app.item(t, "Roles")

	app.as(t, "editor@sol.test", rbac.Edit).WithoutRedirects().
		Put(fmt.Sprintf("%s/menu/%d", solHost, roles.ID), itemForm("Roles", "shield", "/roles", "resource", "roles", "parent_id", strconv.FormatInt(*roles.ParentID, 10), "color", "#58c26b")).
		AssertStatus(302)

	if got := app.item(t, "Roles").Color; got != "#58c26b" {
		t.Fatalf("want the new color, got %q", got)
	}
}

type slot struct {
	ID       int64  `json:"id"`
	ParentID *int64 `json:"parent_id"`
}

// layout lists the menu as the editor sends it after a drop: every item, in order, with its parent.
func (a menuApp) layout(t *testing.T, rows ...[2]string) map[string][]slot {
	t.Helper()

	slots := make([]slot, 0, len(rows))
	for _, row := range rows {
		s := slot{ID: a.item(t, row[0]).ID}
		if row[1] != "" {
			parent := a.item(t, row[1]).ID
			s.ParentID = &parent
		}
		slots = append(slots, s)
	}

	return map[string][]slot{"items": slots}
}

func TestMenuItemsCanBeReorderedByDragging(t *testing.T) {
	app := newMenuApp(t)
	editor := app.as(t, "editor@sol.test", rbac.Edit).WithoutRedirects()
	labels := func() string { return app.visible(t, adminUser(t, app)) }
	reorder := solHost + "/menu/reorder"

	// Reordering at both levels.
	editor.PostJSON(reorder, app.layout(t,
		[2]string{"Administración", ""}, [2]string{"Menú", "Administración"}, [2]string{"Usuarios", "Administración"}, [2]string{"Roles", "Administración"},
		[2]string{"Dashboard", ""})).AssertStatus(302)
	if got := labels(); got != "Administración[Menú, Usuarios, Roles], Dashboard" {
		t.Fatalf("reordering: %s", got)
	}

	// An item moves into a group, and another leaves it.
	editor.PostJSON(reorder, app.layout(t,
		[2]string{"Administración", ""}, [2]string{"Menú", "Administración"}, [2]string{"Usuarios", "Administración"}, [2]string{"Dashboard", "Administración"},
		[2]string{"Roles", ""})).AssertStatus(302)
	if got := labels(); got != "Administración[Menú, Usuarios, Dashboard], Roles" {
		t.Fatalf("moving between levels: %s", got)
	}

	// Positions are stored as 1, 2, 3 within each parent.
	menu := app.item(t, "Menú")
	usuarios := app.item(t, "Usuarios")
	roles := app.item(t, "Roles")
	if menu.SortOrder != 1 || usuarios.SortOrder != 2 || roles.SortOrder != 2 {
		t.Fatalf("sort orders per parent: Menú %d, Usuarios %d, Roles %d", menu.SortOrder, usuarios.SortOrder, roles.SortOrder)
	}
	if menu.ParentID == nil || roles.ParentID != nil {
		t.Fatalf("parents: %+v %+v", menu.ParentID, roles.ParentID)
	}
}

func TestADropThatBreaksTheMenuIsRefusedWholesale(t *testing.T) {
	app := newMenuApp(t)
	otro := models.MenuItem{Label: "Otro grupo", Icon: "folder", SortOrder: 9, Active: true}
	if err := model.Create(app.ctx, &otro); err != nil {
		t.Fatal(err)
	}
	editor := app.as(t, "editor@sol.test", rbac.Edit).WithoutRedirects()
	reorder := solHost + "/menu/reorder"
	labels := func() string { return app.visible(t, adminUser(t, app)) }
	before := labels()
	full := func(overrides map[string]string) [][2]string {
		parent := map[string]string{"Dashboard": "", "Administración": "", "Usuarios": "Administración", "Roles": "Administración", "Menú": "Administración", "Otro grupo": ""}
		for k, v := range overrides {
			parent[k] = v
		}
		order := []string{"Dashboard", "Administración", "Usuarios", "Roles", "Menú", "Otro grupo"}
		rows := make([][2]string, 0, len(order))
		for _, label := range order {
			rows = append(rows, [2]string{label, parent[label]})
		}

		return rows
	}

	cases := map[string][][2]string{
		"a group inside a group":       full(map[string]string{"Otro grupo": "Administración"}),
		"a group with children inside": full(map[string]string{"Administración": "Otro grupo"}),
		"a link as a parent":           full(map[string]string{"Roles": "Dashboard"}),
	}
	for name, rows := range cases {
		editor.PostJSON(reorder, app.layout(t, rows...)).AssertStatus(422)
		if got := labels(); got != before {
			t.Fatalf("%s: nothing may change, got %s", name, got)
		}
	}

	// A stale or forged list: an item missing, repeated, or unknown.
	complete := app.layout(t, full(nil)...)
	editor.PostJSON(reorder, map[string][]slot{"items": complete["items"][1:]}).AssertStatus(422)
	editor.PostJSON(reorder, map[string][]slot{"items": append(append([]slot{}, complete["items"]...), complete["items"][0])}).AssertStatus(422)
	editor.PostJSON(reorder, map[string][]slot{"items": append(append([]slot{}, complete["items"][1:]...), slot{ID: 99999})}).AssertStatus(422)
	editor.PostJSON(reorder, map[string][]slot{"items": {}}).AssertStatus(422)
	if got := labels(); got != before {
		t.Fatalf("a refused list must change nothing: %s", got)
	}
}

func TestReorderingNeedsTheEditPermission(t *testing.T) {
	app := newMenuApp(t)
	layout := app.layout(t, [2]string{"Dashboard", ""}, [2]string{"Administración", ""}, [2]string{"Usuarios", "Administración"}, [2]string{"Roles", "Administración"}, [2]string{"Menú", "Administración"})

	app.as(t, "lector@sol.test", rbac.Browse).WithoutRedirects().PostJSON(solHost+"/menu/reorder", layout).AssertForbidden()
	app.client.NewBrowser().PostJSON(solHost+"/menu/reorder", layout).AssertStatus(401)
}
