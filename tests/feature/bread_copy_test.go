package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"zemperlead/bread"
	"zemperlead/models"
	"zemperlead/tests"
)

func TestABreadIsCopiedToTheOtherCompanies(t *testing.T) {
	app := newBreadApp(t)
	luna := tests.Tenant(t, app.client, "luna")
	tests.SampleTables(t, tests.InTenant(t, app.client, luna))
	// A company without the table can't take the BREAD, and must not stop the rest.
	tests.Tenant(t, app.client, "nora")

	root, _ := residentsBread(t, app, func(def *bread.Definition) {
		def.Plural, def.Help, def.Color = "Habitantes", "Aquí se registran los habitantes.", "#e11d48"
	})
	source, err := model.Query[models.Bread]().WhereEq("table_name", "residentes").First(app.ctx(t))
	if err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("%s/breads/%d/copy?tenant=sol", centralHost, source.ID)

	root.Post(path, nil).AssertOK().AssertInertia("Breads/Index").AssertFlash("toast", "LEAD «Habitantes» copiado: 1 creado(s) y 0 actualizado(s). No se pudo en Empresa nora (no tiene la tabla «residentes»).")

	ctx := tests.InTenant(t, app.client, luna)
	copied, err := model.Query[models.Bread]().WhereEq("table_name", "residentes").First(ctx)
	if err != nil {
		t.Fatalf("luna should have the BREAD: %v", err)
	}
	if copied.Plural != "Habitantes" || copied.Color != "#e11d48" || copied.Help == nil || *copied.Help != "Aquí se registran los habitantes." {
		t.Errorf("the copy should look like the original: %+v", copied)
	}
	if fields, _ := model.Query[models.BreadField]().WhereEq("bread_id", copied.ID).Count(ctx); fields == 0 {
		t.Error("the copy should have its fields")
	}
	if has, _ := model.Query[models.MenuItem]().WhereEq("resource", "residentes").Exists(ctx); !has {
		t.Error("luna should have its menu entry, so the screen can be reached")
	}
	if n, _ := model.Query[models.Permission]().WhereEq("resource", "residentes").Count(ctx); n == 0 {
		t.Error("luna should have the permissions of the BREAD")
	}

	// Copying again changes what is there instead of making a second one.
	_, err = model.Query[models.Bread]().WhereEq("table_name", "residentes").First(app.ctx(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := bread.Update(app.ctx(t), source, func() bread.Definition {
		spec, _ := bread.LoadByID(app.ctx(t), source.ID)
		def := spec.Definition()
		def.Plural = "Vecinos"

		return def
	}()); err != nil {
		t.Fatal(err)
	}
	root.Post(path, nil).AssertOK().AssertFlash("toast", "LEAD «Vecinos» copiado: 0 creado(s) y 1 actualizado(s). No se pudo en Empresa nora (no tiene la tabla «residentes»).")

	if n, _ := model.Query[models.Bread]().WhereEq("table_name", "residentes").Count(ctx); n != 1 {
		t.Fatalf("luna should still have one BREAD of residentes, got %d", n)
	}
	if again, _ := model.Query[models.Bread]().WhereEq("table_name", "residentes").First(ctx); again.Plural != "Vecinos" {
		t.Errorf("the copy should have been updated, got %q", again.Plural)
	}

	nora, err := model.Query[models.Tenant]().WhereEq("slug", "nora").First(app.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if n, _ := db.Table("breads").Count(tests.InTenant(t, app.client, nora)); n != 0 {
		t.Errorf("nora has no such table, so nothing should have been made there: %d", n)
	}
}

func TestOnlyTheSuperadminCopiesABread(t *testing.T) {
	app := newBreadApp(t)
	residentsBread(t, app, nil)
	source, _ := model.Query[models.Bread]().WhereEq("table_name", "residentes").First(app.ctx(t))

	app.client.NewBrowser().PostJSON(fmt.Sprintf("%s/breads/%d/copy?tenant=sol", centralHost, source.ID), nil).AssertStatus(401)
	app.asAdmin(t).Post(fmt.Sprintf("%s/breads/%d/copy?tenant=sol", solHost, source.ID), nil).AssertStatus(404)
}
