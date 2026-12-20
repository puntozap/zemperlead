package feature_test

import (
	"context"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"zemperlead/bread"
	"zemperlead/models"
	"zemperlead/rbac"
	"zemperlead/tests"
)

// servicesField is the many-to-many relation of a resident, as the superadmin adds it.
func servicesField() bread.Field {
	return bread.Field{
		Column: "servicios", Label: "Servicios", Type: bread.ManyToMany, Browse: true, Read: true, Edit: true, Add: true,
		RelationTable: "servicios", RelationLabel: "nombre",
		RelationPivot: "residente_servicio", RelationKey: "residente_id", RelationPivotKey: "servicio_id",
	}
}

// residentsWithServices has the superadmin make the residents BREAD, with services on it.
func residentsWithServices(t *testing.T, app rolesApp, shape func(*bread.Definition)) *laraveltest.Client {
	t.Helper()

	root, _ := residentsBread(t, app, func(d *bread.Definition) {
		d.Fields = append(d.Fields, servicesField())
		if shape != nil {
			shape(d)
		}
	})

	return root
}

func addServices(t *testing.T, ctx context.Context, names ...string) []int64 {
	t.Helper()

	var ids []int64
	for _, name := range names {
		id, err := db.Table("servicios").InsertGetID(ctx, db.Values{"nombre": name})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}

	return ids
}

func linked(t *testing.T, ctx context.Context, resident int64) []int64 {
	t.Helper()

	ids, err := db.Table("residente_servicio").WhereEq("residente_id", resident).OrderBy("servicio_id").Pluck[int64](ctx, "servicio_id")
	if err != nil {
		t.Fatal(err)
	}

	return ids
}

func TestARelationIsStoredWithItsKeys(t *testing.T) {
	app := newBreadApp(t)
	ctx := app.ctx(t)
	residentsWithServices(t, app, nil)

	stored, err := bread.Load(ctx, "residentes")
	if err != nil {
		t.Fatal(err)
	}
	def := stored.Definition()
	got := field(t, def, "servicios")
	if got.Type != bread.ManyToMany || got.RelationPivot != "residente_servicio" || got.RelationKey != "residente_id" || got.RelationPivotKey != "servicio_id" {
		t.Fatalf("a relation keeps its table, pivot and keys: %+v", got)
	}
}

func TestABreadRelationNeedsAValidDefinition(t *testing.T) {
	app := newBreadApp(t)
	ctx := app.ctx(t)
	root := superadmin(t, app.client)

	// A pivot with an extra column the database insists on can't be filled in.
	for _, statement := range []string{
		"create table pivote_raro (residente_id bigint unsigned not null, servicio_id bigint unsigned not null, nota varchar(20) not null)",
		"create table pivote_texto (residente_id bigint unsigned not null, servicio_id bigint unsigned not null, etiqueta varchar(10) null)",
	} {
		if _, err := db.Exec(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}

	bad := map[string]func(*bread.Field){
		"related-table-is-system":  func(f *bread.Field) { f.RelationTable = "users" },
		"related-table-unknown":    func(f *bread.Field) { f.RelationTable = "no_existe" },
		"label-not-textual":        func(f *bread.Field) { f.RelationLabel = "id" },
		"label-unknown":            func(f *bread.Field) { f.RelationLabel = "no_existe" },
		"pivot-unknown":            func(f *bread.Field) { f.RelationPivot = "no_existe" },
		"pivot-is-system":          func(f *bread.Field) { f.RelationPivot = "permissions" },
		"self-key-missing":         func(f *bread.Field) { f.RelationKey = "no_existe" },
		"related-key-missing":      func(f *bread.Field) { f.RelationPivotKey = "no_existe" },
		"keys-are-the-same":        func(f *bread.Field) { f.RelationPivotKey = f.RelationKey },
		"key-is-not-an-integer":    func(f *bread.Field) { f.RelationPivot = "pivote_texto"; f.RelationPivotKey = "etiqueta" },
		"pivot-has-a-needed-extra": func(f *bread.Field) { f.RelationPivot = "pivote_raro" },
		"name-is-a-column":         func(f *bread.Field) { f.Column = "nombre" },
		"name-is-not-an-id":        func(f *bread.Field) { f.Column = "Con Espacios" },
		"name-too-short":           func(f *bread.Field) { f.Column = "a" },
		"name-reserved":            func(f *bread.Field) { f.Column = "id" },
	}
	for name, shape := range bad {
		def, _ := bread.Suggest(ctx, "residentes")
		def.Slug, def.Plural, def.Singular = "residentes", "Residentes", "Residente"
		relation := servicesField()
		shape(&relation)
		def.Fields = append(def.Fields, relation)

		root.PostJSON(centralHost+"/breads?tenant=sol", def).AssertStatus(422)
		if n, _ := model.Query[models.Bread]().Count(ctx); n != 0 {
			t.Fatalf("%s: an invalid relation must save nothing", name)
		}
	}

	// The same name twice, and a relation the form can not write.
	def, _ := bread.Suggest(ctx, "residentes")
	def.Slug, def.Plural, def.Singular = "residentes", "Residentes", "Residente"
	def.Fields = append(def.Fields, servicesField(), servicesField())
	root.PostJSON(centralHost+"/breads?tenant=sol", def).AssertStatus(422)

	def, _ = bread.Suggest(ctx, "unidades")
	def.Slug, def.Plural, def.Singular = "unidades", "Unidades", "Unidad"
	children := bread.Field{
		Column: "residentes", Label: "Residentes", Type: bread.HasMany, Read: true, Edit: true,
		RelationTable: "residentes", RelationLabel: "nombre", RelationKey: "unidad_id",
	}
	def.Fields = append(def.Fields, children)
	root.PostJSON(centralHost+"/breads?tenant=sol", def).AssertStatus(422)
}

func TestManyToManyRelationsAreWrittenToThePivot(t *testing.T) {
	app := newBreadApp(t)
	ctx := app.ctx(t)
	residentsWithServices(t, app, nil)
	admin := app.asAdmin(t)
	ids := addServices(t, ctx, "Gimnasio", "Piscina", "Salón")

	admin.WithoutRedirects().PostJSON(residentsPath, map[string]any{
		"nombre": "Ana", "activo": true, "servicios": []any{ids[0], ids[1], ids[0]},
	}).AssertStatus(302)
	if got := linked(t, ctx, 1); !slices.Equal(got, ids[:2]) {
		t.Fatalf("a repeated option is stored once: want %v, got %v", ids[:2], got)
	}

	admin.WithoutRedirects().PutJSON(residentsPath+"/1", map[string]any{"nombre": "Ana", "servicios": []any{ids[2]}}).AssertStatus(302)
	if got := linked(t, ctx, 1); !slices.Equal(got, ids[2:]) {
		t.Fatalf("saving replaces the set: want %v, got %v", ids[2:], got)
	}

	admin.WithoutRedirects().PutJSON(residentsPath+"/1", map[string]any{"nombre": "Ana B"}).AssertStatus(302)
	if got := linked(t, ctx, 1); !slices.Equal(got, ids[2:]) {
		t.Fatalf("a form that doesn't send the relation leaves it alone: %v", got)
	}

	admin.WithoutRedirects().PutJSON(residentsPath+"/1", map[string]any{"nombre": "Ana B", "servicios": []any{}}).AssertStatus(302)
	if got := linked(t, ctx, 1); len(got) != 0 {
		t.Fatalf("an empty list clears the relation: %v", got)
	}

	// A resident without services is fine; one with numbers as text too.
	admin.WithoutRedirects().PostJSON(residentsPath, map[string]any{"nombre": "Beto", "activo": true}).AssertStatus(302)
	if got := linked(t, ctx, 2); len(got) != 0 {
		t.Fatalf("no services chosen, none stored: %v", got)
	}
	admin.WithoutRedirects().PutJSON(residentsPath+"/2", map[string]any{"nombre": "Beto", "servicios": []any{"1", "2"}}).AssertStatus(302)
	if got := linked(t, ctx, 2); !slices.Equal(got, ids[:2]) {
		t.Fatalf("ids sent as text count: %v", got)
	}
}

func TestARelationRefusesWhatIsNotARelatedRow(t *testing.T) {
	app := newBreadApp(t)
	ctx := app.ctx(t)
	residentsWithServices(t, app, nil)
	admin := app.asAdmin(t)
	ids := addServices(t, ctx, "Gimnasio")

	for name, body := range map[string]any{
		"unknown-id": []any{9999},
		"not-a-list": "1",
		"text":       []any{"abc"},
		"object":     []any{map[string]any{"id": 1}},
		"negative":   []any{-1},
		"too-many":   make([]any, 501),
	} {
		admin.PostJSON(residentsPath, map[string]any{"nombre": "Luis", "activo": true, "servicios": body}).AssertStatus(422)
		if countResidents(t, ctx) != 0 {
			t.Fatalf("%s: an invalid relation must not store the record", name)
		}
	}

	// A mistake in the relation undoes the whole save, not just the relation.
	admin.WithoutRedirects().PostJSON(residentsPath, map[string]any{"nombre": "Eva", "activo": true, "servicios": ids}).AssertStatus(302)
	admin.PutJSON(residentsPath+"/1", map[string]any{"nombre": "Nuevo", "servicios": []any{9999}}).AssertStatus(422)
	spec, _ := bread.Load(ctx, "residentes")
	row, _, _ := spec.Find(ctx, 1)
	if row["nombre"] != "Eva" || !slices.Equal(linked(t, ctx, 1), ids) {
		t.Fatalf("nothing of a refused save is kept: %#v %v", row, linked(t, ctx, 1))
	}
}

func TestARequiredRelationNeedsAtLeastOne(t *testing.T) {
	app := newBreadApp(t)
	ctx := app.ctx(t)
	residentsWithServices(t, app, func(d *bread.Definition) { field(t, *d, "servicios").Required = true })
	admin := app.asAdmin(t)
	ids := addServices(t, ctx, "Gimnasio")

	admin.PostJSON(residentsPath, map[string]any{"nombre": "Ana", "activo": true}).AssertStatus(422)
	admin.PostJSON(residentsPath, map[string]any{"nombre": "Ana", "activo": true, "servicios": []any{}}).AssertStatus(422)
	admin.WithoutRedirects().PostJSON(residentsPath, map[string]any{"nombre": "Ana", "activo": true, "servicios": ids}).AssertStatus(302)
	admin.PutJSON(residentsPath+"/1", map[string]any{"nombre": "Ana", "servicios": []any{}}).AssertStatus(422)
}

func TestRelatedRowsAreReadWithTheirLabels(t *testing.T) {
	app := newBreadApp(t)
	ctx := app.ctx(t)
	residentsWithServices(t, app, nil)
	admin := app.asAdmin(t)
	ids := addServices(t, ctx, "Piscina", "Gimnasio")

	admin.WithoutRedirects().PostJSON(residentsPath, map[string]any{"nombre": "Ana", "activo": true, "servicios": ids}).AssertStatus(302)
	admin.WithoutRedirects().PostJSON(residentsPath, map[string]any{"nombre": "Beto", "activo": true}).AssertStatus(302)

	spec, _ := bread.Load(ctx, "residentes")
	row, _, _ := spec.Find(ctx, 1)
	options, ok := row["servicios"].([]bread.Option)
	if !ok || len(options) != 2 || options[0].Label != "Gimnasio" || options[1].Label != "Piscina" {
		t.Fatalf("a relation reads as its rows, by label: %#v", row["servicios"])
	}

	list := admin.Get(residentsPath)
	list.AssertProp("listing.total", 2)
	list.AssertSee("Gimnasio")
	admin.Get(residentsPath+"/1").AssertOK().AssertProp("record.servicios.0.label", "Gimnasio").AssertProp("record.servicios.1.label", "Piscina")

	row, _, _ = spec.Find(ctx, 2)
	if related, _ := row["servicios"].([]bread.Option); len(related) != 0 {
		t.Fatalf("a record with nothing related has an empty list: %#v", row["servicios"])
	}

	form := admin.Get(residentsPath + "/1/edit")
	form.AssertProp("options.servicios.0.label", "Gimnasio").AssertProp("options.servicios.1.label", "Piscina")
}

func TestHasManyIsReadOnlyAndListsTheChildren(t *testing.T) {
	app := newBreadApp(t)
	ctx := app.ctx(t)
	root := superadmin(t, app.client)

	def, _ := bread.Suggest(ctx, "unidades")
	def.Slug, def.Plural, def.Singular = "unidades", "Unidades", "Unidad"
	def.Fields = append(def.Fields, bread.Field{
		Column: "residentes", Label: "Residentes", Type: bread.HasMany, Browse: true, Read: true,
		RelationTable: "residentes", RelationLabel: "nombre", RelationKey: "unidad_id",
	}, bread.Field{
		Column: "primero", Label: "Primer residente", Type: bread.HasOne, Read: true,
		RelationTable: "residentes", RelationLabel: "nombre", RelationKey: "unidad_id",
	})
	root.WithoutRedirects().PostJSON(centralHost+"/breads?tenant=sol", def).AssertStatus(302)

	unit, _ := db.Table("unidades").InsertGetID(ctx, db.Values{"nombre": "Torre A"})
	other, _ := db.Table("unidades").InsertGetID(ctx, db.Values{"nombre": "Torre B"})
	for _, name := range []string{"Beto", "Ana"} {
		db.Table("residentes").Insert(ctx, db.Values{"nombre": name, "unidad_id": unit})
	}
	db.Table("residentes").Insert(ctx, db.Values{"nombre": "Zoe", "unidad_id": other})

	admin := app.asAdmin(t)
	admin.Get(solHost+"/b/unidades/1").AssertOK().
		AssertProp("record.residentes.0.label", "Ana").AssertProp("record.residentes.1.label", "Beto").
		AssertProp("record.primero.0.label", "Ana")
	admin.Get(solHost+"/b/unidades").AssertOK().AssertProp("listing.rows.0.residentes.0.label", "Zoe").AssertProp("listing.rows.1.residentes.0.label", "Ana")

	// It can't be written: nothing in the request moves a resident to another unit.
	admin.WithoutRedirects().PutJSON(solHost+"/b/unidades/1", map[string]any{"nombre": "Torre A", "residentes": []any{3}}).AssertStatus(302)
	if n, _ := db.Table("residentes").WhereEq("unidad_id", unit).Count(ctx); n != 2 {
		t.Fatalf("a has-many relation is read only: %d residents left in the unit", n)
	}
}

func TestDeletingARecordRemovesItsPivotRows(t *testing.T) {
	app := newBreadApp(t)
	ctx := app.ctx(t)
	residentsWithServices(t, app, nil)
	admin := app.asAdmin(t)
	ids := addServices(t, ctx, "Gimnasio")

	admin.WithoutRedirects().PostJSON(residentsPath, map[string]any{"nombre": "Ana", "activo": true, "servicios": ids}).AssertStatus(302)
	admin.WithoutRedirects().Delete(residentsPath + "/1").AssertStatus(302)

	if n, _ := db.Table("residente_servicio").Count(ctx); n != 0 {
		t.Fatalf("the links go with the record: %d left", n)
	}
	if n, _ := db.Table("servicios").Count(ctx); n != 1 {
		t.Fatal("the related rows stay")
	}
}

// A relation shows what is in another table, so only whoever may browse that
// table's own BREAD sees it, and only they can change it.
func TestARelationFollowsThePermissionsOfTheRelatedBread(t *testing.T) {
	app := newBreadApp(t)
	ctx := app.ctx(t)
	root := residentsWithServices(t, app, nil)
	ids := addServices(t, ctx, "Gimnasio")

	def, _ := bread.Suggest(ctx, "servicios")
	def.Slug, def.Plural, def.Singular = "servicios", "Servicios", "Servicio"
	root.WithoutRedirects().PostJSON(centralHost+"/breads?tenant=sol", def).AssertStatus(302)

	admin := app.asAdmin(t)
	admin.WithoutRedirects().PostJSON(residentsPath, map[string]any{"nombre": "Ana", "activo": true, "servicios": ids}).AssertStatus(302)

	role := tests.RoleFor(t, ctx, "Portería", "residentes", rbac.Browse, rbac.Read, rbac.Edit)
	tests.UserIn(t, ctx, "porteria@sol.test", &role)
	porter := tests.LogIn(t, app.client, "sol.example.com", "porteria@sol.test").WithoutRedirects()

	porter.Get(residentsPath + "/1").AssertOK().AssertDontSee("Gimnasio").AssertDontSee("many_to_many")
	porter.Get(residentsPath).AssertOK().AssertDontSee("Gimnasio")

	porter.PutJSON(residentsPath+"/1", map[string]any{"nombre": "Ana", "servicios": []any{}}).AssertStatus(302)
	if !slices.Equal(linked(t, ctx, 1), ids) {
		t.Fatal("a role that can't see the related table can't change the relation either")
	}

	tests.Grant(t, ctx, role, "servicios", rbac.Browse)
	porter.Get(residentsPath + "/1").AssertOK().AssertSee("Gimnasio")
	porter.PutJSON(residentsPath+"/1", map[string]any{"nombre": "Ana", "servicios": []any{}}).AssertStatus(302)
	if got := linked(t, ctx, 1); len(got) != 0 {
		t.Fatalf("with permission over both, the relation is written: %v", got)
	}
}
