package feature_test

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"zemperlead/bread"
	"zemperlead/models"
	"zemperlead/rbac"
	"zemperlead/tests"
)

const residentsPath = solHost + "/b/residentes"

// field returns the field of a definition for column.
func field(t *testing.T, def bread.Definition, column string) *bread.Field {
	t.Helper()

	i := slices.IndexFunc(def.Fields, func(f bread.Field) bool { return f.Column == column })
	if i < 0 {
		t.Fatalf("no field %q in %+v", column, def.Fields)
	}

	return &def.Fields[i]
}

// residentsBread has the superadmin make the BREAD of sol's residentes table.
// shape may adjust the proposed definition before it is saved.
func residentsBread(t *testing.T, app rolesApp, shape func(*bread.Definition)) (*laraveltest.Client, bread.Definition) {
	t.Helper()

	def, err := bread.Suggest(app.ctx(t), "residentes")
	if err != nil {
		t.Fatal(err)
	}
	def.Slug, def.Plural, def.Singular = "residentes", "Residentes", "Residente"
	if shape != nil {
		shape(&def)
	}

	root := superadmin(t, app.client)
	root.WithoutRedirects().PostJSON(centralHost+"/breads?tenant=sol", def).AssertStatus(302)

	return root, def
}

func countResidents(t *testing.T, ctx context.Context) int {
	t.Helper()

	n, err := db.Table("residentes").Count(ctx)
	if err != nil {
		t.Fatal(err)
	}

	return n
}

func TestSuggestingABreadReadsTheTable(t *testing.T) {
	app := newBreadApp(t)
	def, err := bread.Suggest(app.ctx(t), "residentes")
	if err != nil {
		t.Fatal(err)
	}

	for column, want := range map[string]string{
		"nombre": bread.Text, "email": bread.Email, "activo": bread.Boolean, "fecha_ingreso": bread.Date,
		"notas": bread.Textarea, "unidad_id": bread.Relation,
	} {
		if got := field(t, def, column).Type; got != want {
			t.Errorf("%s: want type %s, got %s", column, want, got)
		}
	}
	unit := field(t, def, "unidad_id")
	if unit.RelationTable != "unidades" || unit.RelationLabel != "nombre" {
		t.Fatalf("a foreign key becomes a relation that names rows by their nombre: %+v", unit)
	}
	if !field(t, def, "nombre").Required || field(t, def, "email").Required {
		t.Fatal("only what the database refuses to leave empty is required")
	}
	if def.TitleColumn != "nombre" {
		t.Fatalf("the first text column names a row: %q", def.TitleColumn)
	}
	for _, f := range def.Fields {
		if f.Column == "id" || f.Column == "created_at" || f.Column == "updated_at" {
			t.Fatalf("%s is kept by the app, not shown as a field", f.Column)
		}
	}
	if field(t, def, "notas").Browse {
		t.Fatal("long text stays out of the list")
	}
}

func TestSystemTablesCanNotBecomeABread(t *testing.T) {
	app := newBreadApp(t)
	ctx := app.ctx(t)
	root := superadmin(t, app.client)

	for _, table := range []string{"users", "roles", "permissions", "menu_items", "breads", "migrations"} {
		if ok, _, _ := bread.Eligible(ctx, table); ok {
			t.Errorf("%s belongs to the app and must not be opened", table)
		}
	}

	def := bread.Definition{
		Table: "users", Slug: "usuarios", Singular: "U", Plural: "Usuarios", Icon: "users", Color: "brand",
		Fields: []bread.Field{{Column: "password", Label: "Clave", Type: bread.Text, Browse: true, Read: true}},
	}
	root.PostJSON(centralHost+"/breads?tenant=sol", def).AssertStatus(422)
	if n, _ := model.Query[models.Bread]().Count(ctx); n != 0 {
		t.Fatalf("nothing is saved: %d", n)
	}
}

func TestSuperadminMakesABread(t *testing.T) {
	app := newBreadApp(t)
	ctx := app.ctx(t)
	residentsBread(t, app, nil)

	stored, err := bread.Load(ctx, "residentes")
	if err != nil {
		t.Fatalf("the BREAD must be saved in the company's own database: %v", err)
	}
	if !stored.Bread.HasTimestamps || len(stored.Fields) < 8 || !stored.Fields[0].Required {
		t.Fatalf("unexpected BREAD: %+v", stored)
	}

	// Its five permissions exist for every role: all for the protected one, none for the rest.
	roles, _ := model.Query[models.Role]().Get(ctx)
	for _, role := range roles {
		perm, err := model.Query[models.Permission]().WhereEq("role_id", role.ID).WhereEq("resource", "residentes").First(ctx)
		if err != nil {
			t.Fatalf("role %s has no permission row: %v", role.Slug, err)
		}
		everything := role.Slug == rbac.ProtectedSlug
		if perm.CanBrowse != everything || perm.CanRead != everything || perm.CanEdit != everything || perm.CanAdd != everything || perm.CanDelete != everything {
			t.Errorf("role %s: %+v", role.Slug, perm)
		}
	}

	item, err := model.Query[models.MenuItem]().WhereEq("resource", "residentes").First(ctx)
	if err != nil || item.URL == nil || *item.URL != "/b/residentes" || item.Label != "Residentes" || !item.Active {
		t.Fatalf("the BREAD gets its menu entry: %+v (%v)", item, err)
	}

	// The matrix of roles and the menu form offer the new resource.
	admin := app.asAdmin(t)
	resident := app.role(t, "residente")
	admin.Get(fmt.Sprintf("%s/roles/%d/edit", solHost, resident.ID)).AssertOK().AssertProp("resources.4.key", "residentes")
	admin.Get(solHost+"/menu/create").AssertOK().AssertProp("resources.4.key", "residentes")
}

func TestABreadNeedsAValidDefinition(t *testing.T) {
	app := newBreadApp(t)
	ctx := app.ctx(t)
	root := superadmin(t, app.client)
	bad := map[string]func(*bread.Definition){
		"slug":       func(d *bread.Definition) { d.Slug = "Con Espacios" },
		"slug-users": func(d *bread.Definition) { d.Slug = "users" },
		"plural":     func(d *bread.Definition) { d.Plural = " " },
		"icon":       func(d *bread.Definition) { d.Icon = "nope" },
		"color":      func(d *bread.Definition) { d.Color = "red; x" },
		"column":     func(d *bread.Definition) { d.Fields[0].Column = "no_existe" },
		"id-column":  func(d *bread.Definition) { d.Fields[0].Column = "id" },
		"type":       func(d *bread.Definition) { d.Fields[1].Type = "html" },
		"relation":   func(d *bread.Definition) { field(t, *d, "unidad_id").RelationTable = "users" },
		"label-col":  func(d *bread.Definition) { field(t, *d, "unidad_id").RelationLabel = "piso" },
		"no-browse": func(d *bread.Definition) {
			for i := range d.Fields {
				d.Fields[i].Browse = false
			}
		},
		"title":       func(d *bread.Definition) { d.TitleColumn = "no_existe" },
		"sort":        func(d *bread.Definition) { d.SortColumn = "password" },
		"not-addable": func(d *bread.Definition) { d.Fields[0].Add = false },
	}

	for name, shape := range bad {
		def, _ := bread.Suggest(ctx, "residentes")
		def.Slug, def.Plural, def.Singular = "residentes", "Residentes", "Residente"
		shape(&def)

		root.PostJSON(centralHost+"/breads?tenant=sol", def).AssertStatus(422)
		if n, _ := model.Query[models.Bread]().Count(ctx); n != 0 {
			t.Fatalf("%s: an invalid definition must save nothing", name)
		}
	}

	// A column the database insists on can't be left out.
	def, _ := bread.Suggest(ctx, "residentes")
	def.Slug, def.Plural, def.Singular = "residentes", "Residentes", "Residente"
	def.Fields = slices.DeleteFunc(def.Fields, func(f bread.Field) bool { return f.Column == "nombre" })
	root.PostJSON(centralHost+"/breads?tenant=sol", def).AssertStatus(422)
}

func TestOnlyTheSuperadminBuildsBreads(t *testing.T) {
	app := newBreadApp(t)
	def, _ := bread.Suggest(app.ctx(t), "residentes")
	def.Slug, def.Plural, def.Singular = "residentes", "Residentes", "Residente"

	app.asAdmin(t).PostJSON(solHost+"/breads?tenant=sol", def).AssertStatus(404)
	app.client.NewBrowser().WithoutRedirects().Get(centralHost + "/breads").AssertStatus(302)
	superadmin(t, app.client).Get(centralHost + "/breads").AssertOK().AssertInertia("Breads/Index")
}

func TestTheSuperadminSeesTheTablesOfACompany(t *testing.T) {
	app := newBreadApp(t)
	root, _ := residentsBread(t, app, nil)

	page := root.Get(centralHost + "/breads?tenant=sol").AssertOK().AssertInertia("Breads/Index")
	page.AssertSee("residentes").AssertSee("unidades").AssertSee(`"eligible":true`)
	page.AssertDontSee(`"name":"users"`).AssertDontSee(`"name":"permissions"`).AssertDontSee(`"name":"menu_items"`)
}

func TestRecordsAreCreatedListedChangedAndDeleted(t *testing.T) {
	app := newBreadApp(t)
	ctx := app.ctx(t)
	residentsBread(t, app, nil)
	admin := app.asAdmin(t)

	unit := db.Values{"nombre": "Torre A 101", "piso": 1}
	unitID, err := db.Table("unidades").InsertGetID(ctx, unit)
	if err != nil {
		t.Fatal(err)
	}

	admin.Get(residentsPath).AssertOK().AssertInertia("Records/Index").AssertProp("listing.total", 0)
	admin.Get(residentsPath + "/create").AssertOK().AssertInertia("Records/Form")

	admin.WithoutRedirects().PostJSON(residentsPath, map[string]any{
		"nombre": "  Ana Torres ", "documento": "123", "email": "ANA@Sol.Test", "telefono": "555",
		"unidad_id": unitID, "activo": true, "fecha_ingreso": "2024-03-05", "notas": "Notas largas",
	}).AssertStatus(302)

	if countResidents(t, ctx) != 1 {
		t.Fatal("the resident must be stored")
	}
	spec, _ := bread.Load(ctx, "residentes")
	row, found, err := spec.Find(ctx, 1)
	if err != nil || !found {
		t.Fatalf("find: %v %v", found, err)
	}
	if row["nombre"] != "Ana Torres" || row["email"] != "ana@sol.test" || row["unidad_id"] != unitID || row["activo"] != true || row["fecha_ingreso"] != "2024-03-05" {
		t.Fatalf("values must be cleaned and typed: %#v", row)
	}
	if row["unidad_id__label"] != "Torre A 101" {
		t.Fatalf("a relation also carries the label of what it points at: %#v", row)
	}

	admin.Get(residentsPath).AssertProp("listing.total", 1).AssertProp("listing.rows.0.nombre", "Ana Torres")
	admin.Get(residentsPath+"?q=ana").AssertProp("listing.total", 1)
	admin.Get(residentsPath+"?q=zzz").AssertProp("listing.total", 0)
	admin.Get(residentsPath+"?q=%25").AssertProp("listing.total", 0)
	admin.Get(residentsPath+"/1").AssertOK().AssertInertia("Records/Show").AssertProp("title", "Ana Torres")
	admin.Get(residentsPath + "/1/edit").AssertOK().AssertInertia("Records/Form")

	admin.WithoutRedirects().PutJSON(residentsPath+"/1", map[string]any{"nombre": "Ana T.", "activo": false}).AssertStatus(302)
	row, _, _ = spec.Find(ctx, 1)
	if row["nombre"] != "Ana T." || row["activo"] != false {
		t.Fatalf("update: %#v", row)
	}

	admin.WithoutRedirects().Delete(residentsPath + "/1").AssertStatus(302)
	if countResidents(t, ctx) != 0 {
		t.Fatal("delete must remove the row")
	}
	admin.Get(residentsPath + "/1").AssertNotFound()
}

func TestInvalidRecordsAreRefusedFieldByField(t *testing.T) {
	app := newBreadApp(t)
	ctx := app.ctx(t)
	residentsBread(t, app, nil)
	admin := app.asAdmin(t)
	valid := func(extra map[string]any) map[string]any {
		body := map[string]any{"nombre": "Luis", "activo": true}
		for key, value := range extra {
			body[key] = value
		}

		return body
	}

	cases := map[string]map[string]any{
		"nombre":        valid(map[string]any{"nombre": "  "}),
		"email":         valid(map[string]any{"email": "no-es-correo"}),
		"unidad_id":     valid(map[string]any{"unidad_id": 9999}),
		"fecha_ingreso": valid(map[string]any{"fecha_ingreso": "31/02/2024"}),
		"telefono":      valid(map[string]any{"telefono": strings.Repeat("9", 31)}),
	}
	for name, body := range cases {
		admin.PostJSON(residentsPath, body).AssertStatus(422)
		if countResidents(t, ctx) != 0 {
			t.Fatalf("%s: an invalid record must not be stored", name)
		}
	}

	admin.WithoutRedirects().PostJSON(residentsPath, valid(map[string]any{"documento": "777"})).AssertStatus(302)
	admin.PostJSON(residentsPath, valid(map[string]any{"documento": "777"})).AssertStatus(422)
	if countResidents(t, ctx) != 1 {
		t.Fatal("a duplicate of a unique value is refused with a message, not stored and not a crash")
	}
}

func TestOnlyTheFieldsOfTheBreadCanBeWritten(t *testing.T) {
	app := newBreadApp(t)
	ctx := app.ctx(t)
	residentsBread(t, app, func(d *bread.Definition) {
		f := field(t, *d, "notas")
		f.Add, f.Edit = false, false
		d.Fields = slices.DeleteFunc(d.Fields, func(f bread.Field) bool { return f.Column == "telefono" })
	})
	admin := app.asAdmin(t)

	admin.WithoutRedirects().PostJSON(residentsPath, map[string]any{
		"nombre": "Eva", "notas": "no se puede", "telefono": "999", "id": 500, "created_at": "2001-01-01", "unidad_id": nil,
	}).AssertStatus(302)

	rows, _ := db.Table("residentes").Select("id").Pluck[int64](ctx, "id")
	if len(rows) != 1 || rows[0] == 500 {
		t.Fatalf("id is never taken from the request: %v", rows)
	}
	if notas, _ := db.Table("residentes").Select("notas").Pluck[*string](ctx, "notas"); notas[0] != nil {
		t.Fatalf("a column the BREAD doesn't open for writing stays untouched: %v", *notas[0])
	}
	if phone, _ := db.Table("residentes").Select("telefono").Pluck[*string](ctx, "telefono"); phone[0] != nil {
		t.Fatalf("a column left out of the BREAD stays untouched: %v", *phone[0])
	}
	if created, _ := db.Table("residentes").Select("created_at").Pluck[string](ctx, "created_at"); strings.HasPrefix(created[0], "2001") {
		t.Fatal("timestamps are the app's, not the request's")
	}
}

func TestRecordsFollowTheRolesPermissions(t *testing.T) {
	app := newBreadApp(t)
	ctx := app.ctx(t)
	residentsBread(t, app, nil)
	db.Table("residentes").Insert(ctx, db.Values{"nombre": "Ana"})

	reader := tests.RoleFor(t, ctx, "Portería", "residentes", rbac.Browse)
	tests.UserIn(t, ctx, "porteria@sol.test", &reader)
	porter := tests.LogIn(t, app.client, "sol.example.com", "porteria@sol.test").WithoutRedirects()

	porter.Get(residentsPath).AssertOK()
	porter.Get(residentsPath + "/create").AssertForbidden()
	porter.Get(residentsPath + "/1").AssertForbidden()
	porter.Get(residentsPath + "/1/edit").AssertForbidden()
	porter.PostJSON(residentsPath, map[string]any{"nombre": "X"}).AssertForbidden()
	porter.PutJSON(residentsPath+"/1", map[string]any{"nombre": "X"}).AssertForbidden()
	porter.Delete(residentsPath + "/1").AssertForbidden()

	model.Query[models.Permission]().WhereEq("role_id", reader.ID).WhereEq("resource", "residentes").Update(ctx, db.Values{"can_read": true, "can_delete": true})
	porter.Get(residentsPath + "/1").AssertOK()
	porter.Delete(residentsPath + "/1").AssertStatus(302)
}

func TestBreadsLiveInTheirOwnCompany(t *testing.T) {
	app := newBreadApp(t)
	residentsBread(t, app, nil)
	luna := tests.Tenant(t, app.client, "luna")
	lunaCtx := tests.InTenant(t, app.client, luna)
	admin := app.asAdmin(t)

	admin.Get(residentsPath).AssertOK()
	if n, _ := model.Query[models.Bread]().Count(lunaCtx); n != 0 {
		t.Fatalf("luna must not get sol's BREAD: %d", n)
	}
	for _, path := range []string{"/b/users", "/b/roles", "/b/nope", "/b/residentes/abc"} {
		admin.Get(solHost + path).AssertNotFound()
	}
}

func TestDeletingABreadKeepsTheTableButNotTheScreens(t *testing.T) {
	app := newBreadApp(t)
	ctx := app.ctx(t)
	root, _ := residentsBread(t, app, nil)
	db.Table("residentes").Insert(ctx, db.Values{"nombre": "Ana"})
	spec, _ := bread.Load(ctx, "residentes")

	root.WithoutRedirects().Delete(fmt.Sprintf("%s/breads/%d?tenant=sol", centralHost, spec.Bread.ID)).AssertStatus(302)

	if countResidents(t, ctx) != 1 {
		t.Fatal("the table and its rows must survive")
	}
	if n, _ := model.Query[models.Permission]().WhereEq("resource", "residentes").Count(ctx); n != 0 {
		t.Fatalf("its permissions go with it: %d", n)
	}
	if n, _ := model.Query[models.MenuItem]().WhereEq("resource", "residentes").Count(ctx); n != 0 {
		t.Fatal("its menu entry goes with it")
	}
	app.asAdmin(t).Get(residentsPath).AssertNotFound()
}

func TestEditingABreadUpdatesItsMenuEntry(t *testing.T) {
	app := newBreadApp(t)
	ctx := app.ctx(t)
	root, def := residentsBread(t, app, nil)
	spec, _ := bread.Load(ctx, "residentes")
	path := fmt.Sprintf("%s/breads/%d?tenant=sol", centralHost, spec.Bread.ID)

	root.Get(fmt.Sprintf("%s/breads/%d/edit?tenant=sol", centralHost, spec.Bread.ID)).AssertOK().AssertInertia("Breads/Edit")

	def.Plural, def.Icon, def.Color, def.Slug = "Vecinos", "users", "#e11d48", "cambiado"
	root.WithoutRedirects().PutJSON(path, def).AssertStatus(302)

	item, _ := model.Query[models.MenuItem]().WhereEq("resource", "residentes").First(ctx)
	if item.Label != "Vecinos" || item.Icon != "users" || item.Color != "#e11d48" {
		t.Fatalf("the menu entry follows the BREAD: %+v", item)
	}
	if stored, _ := bread.Load(ctx, "residentes"); stored.Bread.Slug != "residentes" {
		t.Fatal("the slug is what permissions are stored under: it never changes")
	}
}
