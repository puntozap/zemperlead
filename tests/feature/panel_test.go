package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"

	"zemperlead/bread"
	"zemperlead/rbac"
	"zemperlead/tests"
)

const summaryPath = residentsPath + "/summary"

// residentsPanel is the panel of the residents BREAD: the period is set by the
// day they moved in, the results are broken down by unit, and filtered by whether
// they are active.
func residentsPanel(d *bread.Definition) {
	d.DateColumn = "fecha_ingreso"
	d.Panel = bread.Panel{GroupBy: "unidad_id", Filters: []string{"activo"}}
}

type resident struct {
	name   string
	unit   int64
	day    time.Time
	active bool
}

func addResidents(t *testing.T, app rolesApp, residents ...resident) {
	t.Helper()

	ctx := app.ctx(t)
	for _, r := range residents {
		values := db.Values{"nombre": r.name, "activo": r.active, "fecha_ingreso": r.day.Format("2006-01-02"), "created_at": time.Now(), "updated_at": time.Now()}
		if r.unit != 0 {
			values["unidad_id"] = r.unit
		}
		if _, err := db.Table("residentes").InsertGetID(ctx, values); err != nil {
			t.Fatal(err)
		}
	}
}

func addUnit(t *testing.T, app rolesApp, name string, floor int) int64 {
	t.Helper()

	id, err := db.Table("unidades").InsertGetID(app.ctx(t), db.Values{"nombre": name, "piso": floor, "torre": "T" + name[:1], "created_at": time.Now(), "updated_at": time.Now()})
	if err != nil {
		t.Fatal(err)
	}

	return id
}

func thisMonth() time.Time { return time.Now() }

func TestThePanelIsStoredWithTheBread(t *testing.T) {
	app := newBreadApp(t)
	residentsBread(t, app, func(d *bread.Definition) {
		residentsPanel(d)
		d.Help = "  Aquí registras a quienes viven en el condominio.  "
	})

	spec, err := bread.Load(app.ctx(t), "residentes")
	if err != nil {
		t.Fatal(err)
	}
	def := spec.Definition()
	if def.DateColumn != "fecha_ingreso" || def.Panel.GroupBy != "unidad_id" || len(def.Panel.Filters) != 1 || def.Panel.Filters[0] != "activo" ||
		def.Help != "Aquí registras a quienes viven en el condominio." {
		t.Fatalf("the panel should come back as it was saved: %+v", def)
	}
}

func TestThePanelNeedsRealColumns(t *testing.T) {
	app := newBreadApp(t)
	ctx := app.ctx(t)
	root := superadmin(t, app.client)
	bad := map[string]func(*bread.Definition){
		"date column that is not a date":  func(d *bread.Definition) { d.DateColumn = "nombre" },
		"date column that does not exist": func(d *bread.Definition) { d.DateColumn = "no_existe" },
		"sum of a text":                   func(d *bread.Definition) { d.Panel.Sum = []string{"nombre"} },
		"sum of nothing":                  func(d *bread.Definition) { d.Panel.Sum = []string{"no_existe"} },
		"group by a long text":            func(d *bread.Definition) { d.Panel.GroupBy = "notas" },
		"group by a quote":                func(d *bread.Definition) { d.Panel.GroupBy = "nombre`; drop table users; --" },
		"filter by a date":                func(d *bread.Definition) { d.Panel.Filters = []string{"fecha_ingreso"} },
		"too many filters": func(d *bread.Definition) {
			d.Panel.Filters = []string{"nombre", "email", "telefono", "documento", "activo"}
		},
		"help too long": func(d *bread.Definition) { d.Help = string(make([]byte, 2001)) },
	}

	for name, shape := range bad {
		def, _ := bread.Suggest(ctx, "residentes")
		def.Slug, def.Plural, def.Singular = "residentes", "Residentes", "Residente"
		if name == "help too long" {
			def.Help = fmt.Sprintf("%02001d", 0)
		}
		shape(&def)

		root.PostJSON(centralHost+"/breads?tenant=sol", def).AssertStatus(422)
		if n, _ := db.Table("breads").Count(ctx); n != 0 {
			t.Fatalf("%s: an invalid panel must save nothing", name)
		}
	}
}

func TestTheSummaryCountsThePeriodAndBreaksItDown(t *testing.T) {
	app := newBreadApp(t)
	residentsBread(t, app, residentsPanel)
	norte, sur := addUnit(t, app, "Norte", 1), addUnit(t, app, "Sur", 2)
	today := thisMonth()
	addResidents(t, app,
		resident{"Ana", norte, today, true},
		resident{"Beto", norte, today, true},
		resident{"Carla", sur, today, false},
		resident{"Diego", 0, today, true},
		resident{"Elena", sur, today.AddDate(-1, 0, 0), true},
	)
	admin := app.asAdmin(t)

	// This month: four of the five moved in, and the unit tells them apart.
	admin.GetJSON(summaryPath).AssertOK().
		AssertJSONPath("count", float64(4)).
		AssertJSONPath("group_by", "unidad_id").
		AssertJSONPath("groups.0.label", "Norte").AssertJSONPath("groups.0.count", float64(2)).
		AssertJSONCount("groups", 3)

	// A filter narrows the group it applies to.
	admin.GetJSON(summaryPath+"?f_activo=0").AssertOK().
		AssertJSONPath("count", float64(1)).AssertJSONPath("groups.0.label", "Sur")

	// A wider period reaches the one from last year.
	from := today.AddDate(-1, 0, 0).Format("2006-01-02")
	admin.GetJSON(summaryPath+"?from="+from+"&to="+today.Format("2006-01-02")).AssertOK().AssertJSONPath("count", float64(5))

	// The search looks in the listed text columns.
	admin.GetJSON(summaryPath+"?q=carl").AssertOK().AssertJSONPath("count", float64(1))
}

func TestTheSummaryAddsUpTheColumnsTheBreadSets(t *testing.T) {
	app := newBreadApp(t)
	root := superadmin(t, app.client)
	def, err := bread.Suggest(app.ctx(t), "unidades")
	if err != nil {
		t.Fatal(err)
	}
	def.Slug, def.Plural, def.Singular = "unidades", "Unidades", "Unidad"
	def.Panel = bread.Panel{Sum: []string{"piso"}, GroupBy: "torre"}
	root.WithoutRedirects().PostJSON(centralHost+"/breads?tenant=sol", def).AssertStatus(302)

	addUnit(t, app, "Norte", 1)
	addUnit(t, app, "Nube", 5)
	addUnit(t, app, "Sur", 3)

	app.asAdmin(t).GetJSON(solHost+"/b/unidades/summary").AssertOK().
		AssertJSONPath("count", float64(3)).
		AssertJSONPath("totals.0.column", "piso").AssertJSONPath("totals.0.value", float64(9)).
		AssertJSONPath("groups.0.label", "TN").AssertJSONPath("groups.0.count", float64(2)).AssertJSONPath("groups.0.totals.0", float64(6))
}

func TestASummaryWithoutAPanelOnlyCounts(t *testing.T) {
	app := newBreadApp(t)
	residentsBread(t, app, nil)
	addResidents(t, app, resident{"Ana", 0, thisMonth(), true})

	app.asAdmin(t).GetJSON(summaryPath).AssertOK().
		AssertJSONPath("count", float64(1)).AssertJSONPath("group_by", "").AssertJSONCount("groups", 0).AssertJSONCount("totals", 0)
}

func TestThePeriodMustBeSensible(t *testing.T) {
	app := newBreadApp(t)
	residentsBread(t, app, residentsPanel)
	admin := app.asAdmin(t)

	for name, query := range map[string]string{
		"not a date":   "?from=ayer&to=hoy",
		"backwards":    "?from=2026-12-31&to=2026-12-01",
		"over a year":  "?from=2024-01-01&to=2026-12-01",
		"with a quote": "?from=2026-12-01'--&to=2026-12-31",
	} {
		t.Run(name, func(t *testing.T) { admin.GetJSON(summaryPath + query).AssertStatus(422) })
	}
}

func TestTheSummaryFollowsThePermissionToBrowse(t *testing.T) {
	app := newBreadApp(t)
	residentsBread(t, app, residentsPanel)
	ctx := app.ctx(t)

	reader := tests.RoleFor(t, ctx, "Lector", "residentes", rbac.Browse)
	tests.UserIn(t, ctx, "lector@sol.test", &reader)
	blind := tests.RoleFor(t, ctx, "Sin permiso", "residentes")
	tests.UserIn(t, ctx, "ciego@sol.test", &blind)

	tests.LogIn(t, app.client, "sol.example.com", "lector@sol.test").GetJSON(summaryPath).AssertOK()
	tests.LogIn(t, app.client, "sol.example.com", "ciego@sol.test").GetJSON(summaryPath).AssertForbidden()
	app.client.NewBrowser().GetJSON(summaryPath).AssertStatus(401)
	app.asAdmin(t).GetJSON(solHost + "/b/no-existe/summary").AssertNotFound()
}
