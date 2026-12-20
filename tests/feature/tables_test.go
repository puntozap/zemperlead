package feature_test

import (
	"context"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"zemperlead/bread"
	"zemperlead/models"
	"zemperlead/services"
	"zemperlead/tables"
	"zemperlead/tests"
)

const registryStub = `package tenantmigrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000001_stub", Run: nil},
}
`

// tableApp is an app that may write migrations, into a folder of its own so a
// test never touches the real ones.
type tableApp struct {
	client *laraveltest.Client
	sol    models.Tenant
	dir    string
}

func newTableApp(t *testing.T) tableApp {
	t.Helper()

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "tenantmigrations.go"), []byte(registryStub), 0o644); err != nil {
		t.Fatal(err)
	}

	client := tests.New(t, laraveltest.Env(map[string]string{"TABLES_MIGRATIONS_DIR": dir}))
	sol := tests.Tenant(t, client, "sol")
	tests.SampleTables(t, tests.InTenant(t, client, sol))

	return tableApp{client: client, sol: sol, dir: dir}
}

func (a tableApp) ctx(t *testing.T) context.Context { return tests.InTenant(t, a.client, a.sol) }

func (a tableApp) files(t *testing.T) []string {
	t.Helper()

	files, err := filepath.Glob(filepath.Join(a.dir, "*.go"))
	if err != nil {
		t.Fatal(err)
	}

	return files
}

func (a tableApp) registry(t *testing.T) string {
	t.Helper()

	body, err := os.ReadFile(filepath.Join(a.dir, "tenantmigrations.go"))
	if err != nil {
		t.Fatal(err)
	}

	return string(body)
}

func (a tableApp) hasTable(t *testing.T, ctx context.Context, name string) bool {
	t.Helper()

	has, err := db.From(ctx).Schema().HasTable(ctx, name)
	if err != nil {
		t.Fatal(err)
	}

	return has
}

func paymentsTable() tables.Definition {
	return tables.Definition{Name: "pagos", Columns: []tables.Column{
		{Name: "concepto", Type: tables.String, Length: 120},
		{Name: "monto", Type: tables.Decimal},
		{Name: "pagado", Type: tables.Boolean},
		{Name: "fecha", Type: tables.Date, Nullable: true},
		{Name: "residente_id", Type: tables.Reference, References: "residentes", Nullable: true},
	}}
}

func TestSuperadminMakesATableAndItsMigration(t *testing.T) {
	app := newTableApp(t)
	root := superadmin(t, app.client)

	root.WithoutRedirects().PostJSON(centralHost+"/tables", paymentsTable()).AssertStatus(302)

	ctx := app.ctx(t)
	if !app.hasTable(t, ctx, "pagos") {
		t.Fatal("the table should exist in the company's database")
	}

	columns, err := schema.Columns(ctx, "pagos")
	if err != nil {
		t.Fatal(err)
	}
	types := map[string]string{}
	for _, column := range columns {
		types[column.Name] = column.Type
	}
	for column, want := range map[string]string{
		"concepto": "varchar(120)", "monto": "decimal(12,2)", "pagado": "tinyint(1)",
		"fecha": "date", "residente_id": "bigint unsigned", "created_at": "datetime",
	} {
		if !strings.HasPrefix(types[column], want) {
			t.Errorf("column %s is %q, want %q", column, types[column], want)
		}
	}

	// It is recorded under the name of the file, so tenant:migrate won't run it again.
	files := app.files(t)
	if len(files) != 2 {
		t.Fatalf("want the registry and one migration, got %v", files)
	}
	var written string
	for _, file := range files {
		if !strings.HasSuffix(file, "tenantmigrations.go") {
			written = file
		}
	}
	name := strings.TrimSuffix(filepath.Base(written), ".go")
	if !strings.HasSuffix(name, "_create_pagos_table") {
		t.Fatalf("unexpected migration name %q", name)
	}
	if ran, err := db.Table("migrations").Where("migration", "=", name).Exists(ctx); err != nil || !ran {
		t.Fatalf("the migration should be recorded as run (%v, %v)", ran, err)
	}

	// The file is valid Go, and the registry lists it after the existing ones.
	if _, err := parser.ParseFile(token.NewFileSet(), written, nil, 0); err != nil {
		t.Fatalf("the migration doesn't parse: %v", err)
	}
	registry := app.registry(t)
	if _, err := parser.ParseFile(token.NewFileSet(), "tenantmigrations.go", registry, 0); err != nil {
		t.Fatalf("the registry doesn't parse: %v", err)
	}
	if want := `{Name: "` + name + `", Run: createPagosTable},`; !strings.Contains(registry, want) ||
		strings.Index(registry, "stub") > strings.Index(registry, name) {
		t.Fatalf("the registry should list the migration last:\n%s", registry)
	}

	// The table is ready for a BREAD.
	root.GetJSON(centralHost + "/breads?tenant=sol").AssertOK()
	if ok, _, err := breadEligible(ctx, "pagos"); err != nil || !ok {
		t.Fatalf("a BREAD should be possible on the new table (%v, %v)", ok, err)
	}
}

func TestMigrationIsWrittenAsCode(t *testing.T) {
	def := tables.Definition{Name: "pagos", Columns: []tables.Column{
		{Name: "concepto", Type: tables.String, Length: 120, Unique: true},
		{Name: "detalle", Type: tables.Text, Nullable: true},
		{Name: "cantidad", Type: tables.Integer},
		{Name: "monto", Type: tables.Decimal},
		{Name: "pagado", Type: tables.Boolean},
		{Name: "fecha", Type: tables.Date, Nullable: true},
		{Name: "hecho_en", Type: tables.DateTime, Nullable: true},
		{Name: "residente_id", Type: tables.Reference, References: "residentes", Nullable: true},
		{Name: "etiqueta", Type: tables.String},
	}}

	migration, err := tables.NewMigration(def, time.Date(2026, 12, 16, 15, 30, 45, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}

	if migration.Name != "2026_12_16_153045_create_pagos_table" || migration.Func != "createPagosTable" {
		t.Fatalf("unexpected names: %+v", migration)
	}

	for _, want := range []string{
		"package tenantmigrations",
		"func createPagosTable(ctx context.Context) error {",
		`schema.Create(ctx, "pagos", func(table *schema.Blueprint) {`,
		"table.ID()",
		`table.String("concepto").Length(120).Unique()`,
		`table.Text("detalle").Nullable()`,
		`table.Integer("cantidad")`,
		`table.Decimal("monto", 12, 2)`,
		`table.Boolean("pagado").Default(false)`,
		`table.Date("fecha").Nullable()`,
		`table.DateTime("hecho_en").Nullable()`,
		`table.ForeignID("residente_id").Nullable().References("residentes")`,
		`table.String("etiqueta").Length(255)`,
		"table.Timestamps()",
	} {
		if !strings.Contains(string(migration.Code), want) {
			t.Errorf("the migration should contain %q:\n%s", want, migration.Code)
		}
	}
}

func TestATableNeedsAValidDefinition(t *testing.T) {
	app := newTableApp(t)
	root := superadmin(t, app.client)

	good := func() tables.Definition { return paymentsTable() }
	cases := map[string]func(*tables.Definition){
		"uppercase name":      func(d *tables.Definition) { d.Name = "Pagos" },
		"name with a space":   func(d *tables.Definition) { d.Name = "mis pagos" },
		"name with a quote":   func(d *tables.Definition) { d.Name = `pagos"; drop table users; --` },
		"name that is empty":  func(d *tables.Definition) { d.Name = "" },
		"system table":        func(d *tables.Definition) { d.Name = "users" },
		"table that exists":   func(d *tables.Definition) { d.Name = "residentes" },
		"no columns":          func(d *tables.Definition) { d.Columns = nil },
		"column id":           func(d *tables.Definition) { d.Columns[0].Name = "id" },
		"column created_at":   func(d *tables.Definition) { d.Columns[0].Name = "created_at" },
		"duplicate column":    func(d *tables.Definition) { d.Columns[1].Name = d.Columns[0].Name },
		"column with a quote": func(d *tables.Definition) { d.Columns[0].Name = `a"b` },
		"unknown type":        func(d *tables.Definition) { d.Columns[0].Type = "blob" },
		"string too long":     func(d *tables.Definition) { d.Columns[0].Length = 9000 },
		"unique text": func(d *tables.Definition) {
			d.Columns[0] = tables.Column{Name: "nota", Type: tables.Text, Unique: true}
		},
		"reference to nothing": func(d *tables.Definition) { d.Columns[4].References = "no_existe" },
		"reference to system":  func(d *tables.Definition) { d.Columns[4].References = "menu_items" },
		"reference name":       func(d *tables.Definition) { d.Columns[4].Name = "residente" },
	}

	for name, break_ := range cases {
		t.Run(name, func(t *testing.T) {
			def := good()
			break_(&def)

			root.PostJSON(centralHost+"/tables", def).AssertStatus(422)

			if len(app.files(t)) != 1 {
				t.Fatalf("no migration should be written, got %v", app.files(t))
			}
			if app.hasTable(t, app.ctx(t), "pagos") {
				t.Fatal("no table should be made")
			}
		})
	}
}

func TestATableReachesEveryCompany(t *testing.T) {
	app := newTableApp(t)
	luna := tests.Tenant(t, app.client, "luna")
	tests.SampleTables(t, tests.InTenant(t, app.client, luna))
	root := superadmin(t, app.client)

	root.WithoutRedirects().PostJSON(centralHost+"/tables", paymentsTable()).AssertStatus(302)

	for _, company := range []models.Tenant{app.sol, luna} {
		if !app.hasTable(t, tests.InTenant(t, app.client, company), "pagos") {
			t.Errorf("%s should have the table", company.Slug)
		}
	}
}

func TestOnlyTheSuperadminMakesTables(t *testing.T) {
	app := newTableApp(t)

	app.client.NewBrowser().PostJSON(centralHost+"/tables", paymentsTable()).AssertStatus(401)

	admin := rolesApp{client: app.client, sol: app.sol}.asAdmin(t)
	admin.PostJSON(solHost+"/tables", paymentsTable()).AssertStatus(404)
	admin.Get(solHost + "/tables/create").AssertStatus(404)

	if app.hasTable(t, app.ctx(t), "pagos") || len(app.files(t)) != 1 {
		t.Fatal("nothing should have been made")
	}
}

func TestThereIsNoTableMakerWhereTheCodeIsNotOnDisk(t *testing.T) {
	client := tests.New(t)
	tests.Tenant(t, client, "sol")
	root := superadmin(t, client)

	root.PostJSON(centralHost+"/tables", paymentsTable()).AssertStatus(404)
	root.Get(centralHost+"/tables/create").AssertOK().AssertProp("enabled", false)
}

func TestAFunctionNameThatIsTakenGetsANumber(t *testing.T) {
	app := newTableApp(t)
	root := superadmin(t, app.client)

	taken := "package tenantmigrations\n\nfunc createPagosTable() {}\n"
	if err := os.WriteFile(filepath.Join(app.dir, "otra.go"), []byte(taken), 0o644); err != nil {
		t.Fatal(err)
	}

	root.WithoutRedirects().PostJSON(centralHost+"/tables", paymentsTable()).AssertStatus(302)

	if !app.hasTable(t, app.ctx(t), "pagos") {
		t.Fatal("the table should be made, with a function of its own")
	}
	if !strings.Contains(app.registry(t), "createPagosTable2}") {
		t.Errorf("the list should have the numbered function:\n%s", app.registry(t))
	}
}

func TestAFailureInOneCompanyUndoesTheOthers(t *testing.T) {
	app := newTableApp(t)
	luna := tests.Tenant(t, app.client, "luna")
	lunaCtx := tests.InTenant(t, app.client, luna)
	tests.SampleTables(t, lunaCtx)

	// luna already has a table with that name, with something in it.
	if err := schema.Create(lunaCtx, "pagos", func(table *schema.Blueprint) {
		table.ID()
		table.String("otra_cosa")
	}); err != nil {
		t.Fatal(err)
	}

	// luna is first by name, so make sol's the one that gets undone.
	companies := []models.Tenant{app.sol, luna}
	err := tables.Apply(app.client.Context(), services.From(app.client.Context()).Tenancy, companies, paymentsTable(), "2026_12_16_000000_create_pagos_table")
	if err == nil {
		t.Fatal("the migration should fail where the table already exists")
	}

	if app.hasTable(t, app.ctx(t), "pagos") {
		t.Error("sol should be put back as it was")
	}
	if ran, _ := db.Table("migrations").Where("migration", "=", "2026_12_16_000000_create_pagos_table").Exists(app.ctx(t)); ran {
		t.Error("sol should not keep the record")
	}
	if !app.hasTable(t, lunaCtx, "pagos") {
		t.Error("luna's own table must not be dropped")
	}
	if columns, _ := schema.Columns(lunaCtx, "pagos"); len(columns) != 2 {
		t.Errorf("luna's table should be untouched, has %d columns", len(columns))
	}
}

func breadEligible(ctx context.Context, table string) (bool, string, error) {
	return bread.Eligible(ctx, table)
}

func TestTheRegistryMayHaveWindowsLineEndings(t *testing.T) {
	app := newTableApp(t)
	registry := filepath.Join(app.dir, "tenantmigrations.go")
	if err := os.WriteFile(registry, []byte(strings.ReplaceAll(registryStub, "\n", "\r\n")), 0o644); err != nil {
		t.Fatal(err)
	}

	superadmin(t, app.client).WithoutRedirects().PostJSON(centralHost+"/tables", paymentsTable()).AssertStatus(302)

	src, err := os.ReadFile(registry)
	if err != nil || !strings.Contains(string(src), "createPagosTable") {
		t.Fatalf("the migration should be registered: %v\n%s", err, src)
	}
}

func (a tableApp) hasColumn(t *testing.T, ctx context.Context, table, column string) bool {
	t.Helper()

	columns, err := schema.Columns(ctx, table)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range columns {
		if c.Name == column {
			return true
		}
	}

	return false
}

func extraColumns() tables.Addition {
	return tables.Addition{Table: "unidades", Columns: []tables.Column{
		{Name: "nota_extra", Type: tables.String, Length: 80, Nullable: true},
		{Name: "metros", Type: tables.Decimal, Nullable: true},
		{Name: "habitada", Type: tables.Boolean},
	}}
}

func TestSuperadminAddsColumnsToATable(t *testing.T) {
	app := newTableApp(t)
	luna := tests.Tenant(t, app.client, "luna")
	tests.SampleTables(t, tests.InTenant(t, app.client, luna))

	superadmin(t, app.client).WithoutRedirects().PostJSON(centralHost+"/tables/columns", extraColumns()).AssertStatus(302)

	for _, company := range []models.Tenant{app.sol, luna} {
		ctx := tests.InTenant(t, app.client, company)
		for _, column := range []string{"nota_extra", "metros", "habitada"} {
			if !app.hasColumn(t, ctx, "unidades", column) {
				t.Errorf("%s should have the column %s", company.Slug, column)
			}
		}
	}

	files := app.files(t)
	if len(files) != 2 {
		t.Fatalf("one migration file besides the registry, got %v", files)
	}
	var migration string
	for _, file := range files {
		if filepath.Base(file) != "tenantmigrations.go" {
			migration = file
		}
	}
	src, err := os.ReadFile(migration)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), migration, src, 0); err != nil {
		t.Fatalf("the migration is not valid Go: %v\n%s", err, src)
	}
	for _, want := range []string{`schema.Alter(ctx, "unidades"`, `table.String("nota_extra").Length(80).Nullable()`, `table.Decimal("metros", 12, 2).Nullable()`, `table.Boolean("habitada").Default(false)`} {
		if !strings.Contains(string(src), want) {
			t.Errorf("the migration should contain %q:\n%s", want, src)
		}
	}

	registry, _ := os.ReadFile(filepath.Join(app.dir, "tenantmigrations.go"))
	if !strings.Contains(string(registry), "addNotaExtraMetrosHabitadaToUnidadesTable") {
		t.Errorf("the migration should be in the list:\n%s", registry)
	}
	if ran, _ := db.Table("migrations").Where("migration", "like", "%_add_nota_extra_metros_habitada_to_unidades_table").Exists(app.ctx(t)); !ran {
		t.Error("the company should have it recorded, so tenant:migrate does not run it again")
	}
}

func TestAnAdditionNeedsAValidDefinition(t *testing.T) {
	app := newTableApp(t)
	root := superadmin(t, app.client)
	good := func() tables.Addition {
		return tables.Addition{Table: "unidades", Columns: []tables.Column{{Name: "nota_extra", Type: tables.String, Nullable: true}}}
	}
	cases := map[string]func(*tables.Addition){
		"no table":                func(a *tables.Addition) { a.Table = "" },
		"table that is not there": func(a *tables.Addition) { a.Table = "no_existe" },
		"users":                   func(a *tables.Addition) { a.Table = "users" },
		"a system table":          func(a *tables.Addition) { a.Table = "menu_items" },
		"no columns":              func(a *tables.Addition) { a.Columns = nil },
		"column that exists":      func(a *tables.Addition) { a.Columns[0].Name = "nombre" },
		"column id":               func(a *tables.Addition) { a.Columns[0].Name = "id" },
		"column with a quote":     func(a *tables.Addition) { a.Columns[0].Name = `a"; drop table users; --` },
		"duplicate":               func(a *tables.Addition) { a.Columns = append(a.Columns, a.Columns[0]) },
		"unique that can't be empty": func(a *tables.Addition) {
			a.Columns[0] = tables.Column{Name: "codigo", Type: tables.String, Unique: true}
		},
		"a date that can't be empty": func(a *tables.Addition) {
			a.Columns[0] = tables.Column{Name: "desde", Type: tables.Date}
		},
		"a relation that can't be empty": func(a *tables.Addition) {
			a.Columns[0] = tables.Column{Name: "residente_id", Type: tables.Reference, References: "unidades"}
		},
		"relation to a system table": func(a *tables.Addition) {
			a.Columns[0] = tables.Column{Name: "menu_id", Type: tables.Reference, References: "menu_items", Nullable: true}
		},
	}

	for name, break_ := range cases {
		t.Run(name, func(t *testing.T) {
			add := good()
			break_(&add)

			root.PostJSON(centralHost+"/tables/columns", add).AssertStatus(422)

			if len(app.files(t)) != 1 {
				t.Fatalf("no migration should be written, got %v", app.files(t))
			}
			if app.hasColumn(t, app.ctx(t), "unidades", "nota_extra") {
				t.Fatal("no column should be made")
			}
		})
	}
}

func TestAnAdditionThatFailsInOneCompanyIsUndone(t *testing.T) {
	app := newTableApp(t)
	luna := tests.Tenant(t, app.client, "luna")
	lunaCtx := tests.InTenant(t, app.client, luna)
	tests.SampleTables(t, lunaCtx)

	// luna already has a column with that name.
	if err := schema.Alter(lunaCtx, "unidades", func(table *schema.Blueprint) { table.String("nota_extra").Nullable() }); err != nil {
		t.Fatal(err)
	}

	err := tables.ApplyAddition(app.client.Context(), services.From(app.client.Context()).Tenancy, []models.Tenant{app.sol, luna}, extraColumns(), "2026_12_16_000000_add_columns_to_unidades_table")
	if err == nil {
		t.Fatal("the migration should fail where the column already exists")
	}

	if app.hasColumn(t, app.ctx(t), "unidades", "nota_extra") || app.hasColumn(t, app.ctx(t), "unidades", "metros") {
		t.Error("sol should be put back as it was")
	}
	if !app.hasColumn(t, lunaCtx, "unidades", "nota_extra") {
		t.Error("luna's own column must never be dropped")
	}
	if ran, _ := db.Table("migrations").Where("migration", "=", "2026_12_16_000000_add_columns_to_unidades_table").Exists(app.ctx(t)); ran {
		t.Error("the migration should not stay recorded in sol")
	}
}

func TestOnlyTheSuperadminAddsColumnsAndOnlyToRealTables(t *testing.T) {
	app := newTableApp(t)
	root := superadmin(t, app.client)

	app.client.NewBrowser().PostJSON(centralHost+"/tables/columns", extraColumns()).AssertStatus(401)
	admin := rolesApp{client: app.client, sol: app.sol}.asAdmin(t)
	admin.PostJSON(solHost+"/tables/columns", extraColumns()).AssertStatus(404)
	admin.Get(solHost + "/tables/columns?table=unidades").AssertStatus(404)

	root.Get(centralHost+"/tables/columns?table=unidades").AssertOK().AssertProp("enabled", true).AssertProp("table", "unidades")
	root.Get(centralHost + "/tables/columns?table=users").AssertStatus(404)
	root.Get(centralHost + "/tables/columns?table=no_existe").AssertStatus(404)

	if app.hasColumn(t, app.ctx(t), "unidades", "nota_extra") {
		t.Fatal("nothing should have been made")
	}
}

func drop(table, column, confirm string) tables.Removal {
	return tables.Removal{Table: table, Column: column, Confirm: confirm}
}

// breadOf has the superadmin make a BREAD of sol's table, shaped by shape.
func (a tableApp) breadOf(t *testing.T, table string, shape func(*bread.Definition)) {
	t.Helper()

	def, err := bread.Suggest(a.ctx(t), table)
	if err != nil {
		t.Fatal(err)
	}
	def.Slug, def.Plural, def.Singular = table, table, table
	if shape != nil {
		shape(&def)
	}
	superadmin(t, a.client).WithoutRedirects().PostJSON(centralHost+"/breads?tenant=sol", def).AssertStatus(302)
}

func TestSuperadminDropsAColumnFromEveryCompany(t *testing.T) {
	app := newTableApp(t)
	luna := tests.Tenant(t, app.client, "luna")
	tests.SampleTables(t, tests.InTenant(t, app.client, luna))
	app.breadOf(t, "residentes", func(def *bread.Definition) {
		def.DateColumn = "fecha_ingreso"
		def.Panel = bread.Panel{Sum: []string{}, Filters: []string{"activo"}, GroupBy: "activo"}
	})

	superadmin(t, app.client).WithoutRedirects().PostJSON(centralHost+"/tables/columns/drop", drop("residentes", "activo", "activo")).AssertStatus(302)

	for _, company := range []models.Tenant{app.sol, luna} {
		if app.hasColumn(t, tests.InTenant(t, app.client, company), "residentes", "activo") {
			t.Errorf("%s should have lost the column", company.Slug)
		}
	}

	// The BREAD stops knowing the column instead of breaking on it.
	ctx := app.ctx(t)
	if n, _ := model.Query[models.BreadField]().Where("column_name", "=", "activo").Count(ctx); n != 0 {
		t.Errorf("the BREAD should have forgotten the column, %d fields left", n)
	}
	found, err := model.Query[models.Bread]().Where("table_name", "=", "residentes").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	spec := found.Panel
	if spec != nil && strings.Contains(*spec, "activo") {
		t.Errorf("the panel should have forgotten the column: %s", *spec)
	}

	var migration string
	for _, file := range app.files(t) {
		if filepath.Base(file) != "tenantmigrations.go" {
			migration = file
		}
	}
	src, err := os.ReadFile(migration)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), migration, src, 0); err != nil {
		t.Fatalf("the migration is not valid Go: %v\n%s", err, src)
	}
	for _, want := range []string{`bread.ForgetColumn(ctx, "residentes", "activo")`, `schemautil.DropColumn(ctx, "residentes", "activo")`} {
		if !strings.Contains(string(src), want) {
			t.Errorf("the migration should contain %q:\n%s", want, src)
		}
	}
	if !strings.Contains(app.registry(t), "dropActivoFromResidentesTable") {
		t.Errorf("the migration should be in the list:\n%s", app.registry(t))
	}
	if ran, _ := db.Table("migrations").Where("migration", "like", "%_drop_activo_from_residentes_table").Exists(ctx); !ran {
		t.Error("the company should have it recorded, so tenant:migrate does not run it again")
	}
}

func TestAColumnThatIsAForeignKeyCanBeDropped(t *testing.T) {
	app := newTableApp(t)

	superadmin(t, app.client).WithoutRedirects().PostJSON(centralHost+"/tables/columns/drop", drop("residentes", "unidad_id", "unidad_id")).AssertStatus(302)

	if app.hasColumn(t, app.ctx(t), "residentes", "unidad_id") {
		t.Error("the column should be gone, with the constraint that held it")
	}
}

func TestADropNeedsAValidRequest(t *testing.T) {
	app := newTableApp(t)
	luna := tests.Tenant(t, app.client, "luna")
	tests.SampleTables(t, tests.InTenant(t, app.client, luna))
	root := superadmin(t, app.client)

	// luna loses a column sol still has, so no company can be left half done.
	if err := schema.Alter(tests.InTenant(t, app.client, luna), "residentes", func(table *schema.Blueprint) { table.DropColumn("telefono") }); err != nil {
		t.Fatal(err)
	}

	cases := map[string]tables.Removal{
		"the id":               drop("residentes", "id", "id"),
		"a timestamp":          drop("residentes", "created_at", "created_at"),
		"a system table":       drop("roles", "name", "name"),
		"users":                drop("users", "email", "email"),
		"a table that is not":  drop("nada", "x", "x"),
		"no confirmation":      drop("residentes", "notas", ""),
		"another name":         drop("residentes", "notas", "notes"),
		"a column not in luna": drop("residentes", "telefono", "telefono"),
		"a name with a quote":  drop("residentes", "notas`; drop table users; --", "notas`; drop table users; --"),
	}
	for name, rem := range cases {
		root.WithoutRedirects().PostJSON(centralHost+"/tables/columns/drop", rem).AssertStatus(422)
		if !app.hasColumn(t, app.ctx(t), "residentes", "notas") || !app.hasColumn(t, app.ctx(t), "residentes", "telefono") {
			t.Fatalf("%s: nothing may be dropped on a rejected request", name)
		}
	}
	if len(app.files(t)) != 1 {
		t.Errorf("a rejected request must write nothing, got %v", app.files(t))
	}
}

func TestAColumnTheBreadsNeedStaysUntilTheyLetGo(t *testing.T) {
	app := newTableApp(t)
	root := superadmin(t, app.client)

	// The listing of this BREAD shows nothing but the column.
	app.breadOf(t, "servicios", func(def *bread.Definition) {
		for i := range def.Fields {
			def.Fields[i].Browse = def.Fields[i].Column == "descripcion"
		}
		def.TitleColumn, def.SortColumn = "descripcion", "descripcion"
	})
	root.WithoutRedirects().PostJSON(centralHost+"/tables/columns/drop", drop("servicios", "descripcion", "descripcion")).AssertStatus(422)

	// Another BREAD lists the residents of each unit through unidad_id.
	app.breadOf(t, "unidades", func(def *bread.Definition) {
		def.Fields = append(def.Fields, bread.Field{
			Column: "residentes", Label: "Residentes", Type: bread.HasMany, Read: true, Browse: true,
			RelationTable: "residentes", RelationLabel: "nombre", RelationKey: "unidad_id",
		})
	})
	root.WithoutRedirects().PostJSON(centralHost+"/tables/columns/drop", drop("residentes", "unidad_id", "unidad_id")).AssertStatus(422)
	root.WithoutRedirects().PostJSON(centralHost+"/tables/columns/drop", drop("residentes", "nombre", "nombre")).AssertStatus(422)

	for table, column := range map[string]string{"servicios": "descripcion", "residentes": "unidad_id"} {
		if !app.hasColumn(t, app.ctx(t), table, column) {
			t.Errorf("%s.%s must stay while a BREAD needs it", table, column)
		}
	}
	if len(app.files(t)) != 1 {
		t.Errorf("a blocked drop must write nothing, got %v", app.files(t))
	}
}

func TestOnlyTheSuperadminDropsColumnsAndOnlyWhereMigrationsAreWritten(t *testing.T) {
	app := newTableApp(t)
	body := drop("residentes", "notas", "notas")

	app.client.NewBrowser().PostJSON(centralHost+"/tables/columns/drop", body).AssertStatus(401)
	admin := rolesApp{client: app.client, sol: app.sol}.asAdmin(t)
	admin.PostJSON(solHost+"/tables/columns/drop", body).AssertStatus(404)

	if !app.hasColumn(t, app.ctx(t), "residentes", "notas") {
		t.Error("no request that was refused may drop the column")
	}
}

func TestAColumnAddedDroppedAndAddedAgainGetsANewFunctionName(t *testing.T) {
	app := newTableApp(t)
	root := superadmin(t, app.client)
	add := tables.Addition{Table: "unidades", Columns: []tables.Column{{Name: "solo", Type: tables.String, Length: 40, Nullable: true}}}

	// Migration names carry the second they were made in, so each step waits one.
	root.WithoutRedirects().PostJSON(centralHost+"/tables/columns", add).AssertStatus(302)
	time.Sleep(1100 * time.Millisecond)
	root.WithoutRedirects().PostJSON(centralHost+"/tables/columns/drop", drop("unidades", "solo", "solo")).AssertStatus(302)
	time.Sleep(1100 * time.Millisecond)
	root.WithoutRedirects().PostJSON(centralHost+"/tables/columns", add).AssertStatus(302)

	if !app.hasColumn(t, app.ctx(t), "unidades", "solo") {
		t.Fatal("the column should be back")
	}
	registry := app.registry(t)
	for _, want := range []string{"addSoloToUnidadesTable}", "addSoloToUnidadesTable2}", "dropSoloFromUnidadesTable}"} {
		if !strings.Contains(registry, want) {
			t.Errorf("the list should contain %s:\n%s", want, registry)
		}
	}
	for _, file := range app.files(t) {
		src, _ := os.ReadFile(file)
		if _, err := parser.ParseFile(token.NewFileSet(), file, src, 0); err != nil {
			t.Errorf("%s is not valid Go: %v", file, err)
		}
	}
}

func dropTable(table, confirm string) tables.TableRemoval {
	return tables.TableRemoval{Table: table, Confirm: confirm}
}

func TestSuperadminDropsATableFromEveryCompany(t *testing.T) {
	app := newTableApp(t)
	luna := tests.Tenant(t, app.client, "luna")
	tests.SampleTables(t, tests.InTenant(t, app.client, luna))
	root := superadmin(t, app.client)
	root.WithoutRedirects().PostJSON(centralHost+"/tables", paymentsTable()).AssertStatus(302)
	app.breadOf(t, "pagos", nil)

	root.WithoutRedirects().PostJSON(centralHost+"/tables/drop", dropTable("pagos", "pagos")).AssertStatus(302)

	for _, company := range []models.Tenant{app.sol, luna} {
		if app.hasTable(t, tests.InTenant(t, app.client, company), "pagos") {
			t.Errorf("%s should have lost the table", company.Slug)
		}
	}

	// Its LEAD goes with it, with the permissions and the menu entry.
	ctx := app.ctx(t)
	if n, _ := model.Query[models.Bread]().Where("table_name", "=", "pagos").Count(ctx); n != 0 {
		t.Errorf("the LEAD of the table should be gone, %d left", n)
	}
	if n, _ := model.Query[models.Permission]().Where("resource", "=", "pagos").Count(ctx); n != 0 {
		t.Errorf("its permissions should be gone, %d left", n)
	}
	if n, _ := model.Query[models.MenuItem]().Where("resource", "=", "pagos").Count(ctx); n != 0 {
		t.Errorf("its menu entry should be gone, %d left", n)
	}

	if !strings.Contains(app.registry(t), "dropPagosTable") {
		t.Errorf("the migration should be in the list:\n%s", app.registry(t))
	}
	if ran, _ := db.Table("migrations").Where("migration", "like", "%_drop_pagos_table").Exists(ctx); !ran {
		t.Error("the company should have it recorded, so tenant:migrate does not run it again")
	}
}

func TestATableCanBeCreatedDroppedAndCreatedAgain(t *testing.T) {
	app := newTableApp(t)
	root := superadmin(t, app.client)

	root.WithoutRedirects().PostJSON(centralHost+"/tables", paymentsTable()).AssertStatus(302)
	time.Sleep(1100 * time.Millisecond)
	root.WithoutRedirects().PostJSON(centralHost+"/tables/drop", dropTable("pagos", "pagos")).AssertStatus(302)
	time.Sleep(1100 * time.Millisecond)
	root.WithoutRedirects().PostJSON(centralHost+"/tables", paymentsTable()).AssertStatus(302)

	if !app.hasTable(t, app.ctx(t), "pagos") {
		t.Fatal("the table should be back")
	}
}

func TestADropOfATableNeedsAValidRequest(t *testing.T) {
	app := newTableApp(t)
	root := superadmin(t, app.client)

	cases := map[string]tables.TableRemoval{
		"a system table":      dropTable("roles", "roles"),
		"users":               dropTable("users", "users"),
		"a table that is not": dropTable("nada", "nada"),
		"no confirmation":     dropTable("servicios", ""),
		"another name":        dropTable("servicios", "servicio"),
		"a name with a quote": dropTable("servicios`; drop table users; --", "servicios`; drop table users; --"),
	}
	for name, rem := range cases {
		root.WithoutRedirects().PostJSON(centralHost+"/tables/drop", rem).AssertStatus(422)
		if !app.hasTable(t, app.ctx(t), "servicios") || !app.hasTable(t, app.ctx(t), "users") {
			t.Fatalf("%s: nothing may be dropped on a rejected request", name)
		}
	}
	if len(app.files(t)) != 1 {
		t.Errorf("a rejected request must write nothing, got %v", app.files(t))
	}
}

func TestATableOthersNeedStaysUntilTheyLetGo(t *testing.T) {
	app := newTableApp(t)
	root := superadmin(t, app.client)

	// residentes has a foreign key to unidades, and residente_servicio one to servicios.
	root.WithoutRedirects().PostJSON(centralHost+"/tables/drop", dropTable("unidades", "unidades")).AssertStatus(422)
	root.WithoutRedirects().PostJSON(centralHost+"/tables/drop", dropTable("servicios", "servicios")).AssertStatus(422)

	for _, table := range []string{"unidades", "servicios"} {
		if !app.hasTable(t, app.ctx(t), table) {
			t.Errorf("%s must stay while something needs it", table)
		}
	}
	if len(app.files(t)) != 1 {
		t.Errorf("a blocked drop must write nothing, got %v", app.files(t))
	}
}

func TestOnlyTheSuperadminDropsTables(t *testing.T) {
	app := newTableApp(t)
	body := dropTable("servicios", "servicios")

	app.client.NewBrowser().PostJSON(centralHost+"/tables/drop", body).AssertStatus(401)
	admin := rolesApp{client: app.client, sol: app.sol}.asAdmin(t)
	admin.PostJSON(solHost+"/tables/drop", body).AssertStatus(404)

	if !app.hasTable(t, app.ctx(t), "servicios") {
		t.Error("no request that was refused may drop the table")
	}
}
