package tables

import (
	"context"
	"errors"
	"slices"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/schema"
	"go.laravel.com/web"

	"zemperlead/bread"
	"zemperlead/models"
	"zemperlead/services"
	"zemperlead/tables"
)

// TableQuery says which table the form is about.
type TableQuery struct {
	Table string `json:"table"`
}

// column is what the screen shows of a column the table already has.
type column struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Nullable bool   `json:"nullable"`
}

// Columns shows the form to add columns to a table.
func Columns(r *web.Request) *web.Response {
	services := services.From(r)
	if services.MigrationsDir == "" {
		return inertia.Render("Tables/Columns", inertia.Props{"enabled": false, "table": "", "existing": []column{}, "types": tables.Types, "tables": []string{}, "companies": 0})
	}

	query, err := r.Query[TableQuery]()
	if err != nil {
		return web.Fail(err)
	}
	_, common, companies, err := inventory(r)
	if err != nil {
		return web.Fail(err)
	}
	if query.Table == "users" || bread.IsSystem(query.Table) || !common[query.Table] {
		return web.Abort(404)
	}

	existing, err := columnsOf(r, r.Context(), companies[0], query.Table)
	if err != nil {
		return web.Fail(err)
	}
	names := make([]string, 0, len(common))
	for name := range common {
		if !bread.IsSystem(name) {
			names = append(names, name)
		}
	}
	slices.Sort(names)

	list := make([]column, len(existing))
	for i, c := range existing {
		list[i] = column{Name: c.Name, Type: c.Type, Nullable: c.Nullable}
	}

	return inertia.Render("Tables/Columns", inertia.Props{
		"enabled": true, "table": query.Table, "existing": list, "types": tables.Types,
		"tables": append([]string{"users"}, names...), "companies": len(companies),
	})
}

// AddColumns adds the columns to the table in every company and writes the migration.
func AddColumns(r *web.Request) *web.Response {
	dir := services.From(r).MigrationsDir
	if dir == "" {
		return web.Abort(404)
	}

	add, err := r.JSON[tables.Addition]()
	if err != nil {
		return web.Fail(err)
	}

	_, common, companies, err := inventory(r)
	if err != nil {
		return web.Fail(err)
	}

	have := map[string]bool{}
	for _, company := range companies {
		existing, err := columnsOf(r, r.Context(), company, add.Table)
		if err != nil {
			continue
		}
		for _, c := range existing {
			have[c.Name] = true
		}
	}

	if invalid := tables.CheckAddition(add, common, have); len(invalid) > 0 {
		return web.InvalidErrors(invalid)
	}

	migration, err := tables.NewAdditionMigration(add, time.Now())
	if err != nil {
		return web.Fail(err)
	}
	migration, err = tables.Distinct(dir, migration)
	if err != nil {
		return web.Fail(err)
	}
	if err := tables.Free(dir, migration); err != nil {
		return web.InvalidErrors(fail("columns", "No se puede crear la migración: "+err.Error()+"."))
	}

	manager := services.From(r).Tenancy
	if err := tables.ApplyAddition(r.Context(), manager, companies, add, migration.Name); err != nil {
		return web.InvalidErrors(fail("columns", "No se pudieron agregar las columnas "+err.Error()))
	}
	if _, err := tables.Write(dir, migration); err != nil {
		tables.UndoAddition(r.Context(), manager, companies, add, migration.Name)

		return web.Fail(errors.New("las columnas se quitaron porque no se pudo escribir la migración: " + err.Error()))
	}

	inertia.Flash(r, "toast", "Columnas agregadas a «"+add.Table+"» en "+plural(len(companies))+". Migración: "+migration.Name+". Edita el LEAD para mostrarlas.")

	return web.Redirect("/database")
}

// DropColumn drops one column from the table in every company and writes the
// migration. It can't be undone, so the checks all happen before the first drop.
func DropColumn(r *web.Request) *web.Response {
	dir := services.From(r).MigrationsDir
	if dir == "" {
		return web.Abort(404)
	}

	rem, err := r.JSON[tables.Removal]()
	if err != nil {
		return web.Fail(err)
	}

	_, common, companies, err := inventory(r)
	if err != nil {
		return web.Fail(err)
	}
	if invalid := tables.CheckRemoval(rem, common); len(invalid) > 0 {
		return web.InvalidErrors(invalid)
	}

	manager := services.From(r).Tenancy
	blockers, err := tables.Blockers(r.Context(), manager, companies, rem)
	if err != nil {
		return web.Fail(err)
	}
	if len(blockers) > 0 {
		return web.InvalidErrors(fail("column", tables.Joined(blockers)))
	}

	migration, err := tables.NewRemovalMigration(rem, time.Now())
	if err != nil {
		return web.Fail(err)
	}
	migration, err = tables.Distinct(dir, migration)
	if err != nil {
		return web.Fail(err)
	}
	if err := tables.Free(dir, migration); err != nil {
		return web.InvalidErrors(fail("column", "No se puede crear la migración: "+err.Error()+"."))
	}

	done, err := tables.ApplyRemoval(r.Context(), manager, companies, rem, migration.Name)
	if err != nil && done == 0 {
		return web.InvalidErrors(fail("column", "No se pudo quitar la columna "+err.Error()))
	}
	if _, werr := tables.Write(dir, migration); werr != nil {
		return web.Fail(errors.New("la columna ya se quitó pero no se pudo escribir la migración: " + werr.Error()))
	}
	if err != nil {
		return web.InvalidErrors(fail("column", "La columna se quitó en "+plural(done)+" y falló después "+err.Error()+" Ejecuta «tenant:migrate» para terminar."))
	}

	inertia.Flash(r, "toast", "Columna «"+rem.Column+"» eliminada de «"+rem.Table+"» en "+plural(len(companies))+". Migración: "+migration.Name+".")

	return web.Redirect("/database")
}

// columnsOf reads the columns table has in the company's database.
func columnsOf(r *web.Request, ctx context.Context, company models.Tenant, table string) ([]columnInfo, error) {
	conn, err := services.From(r).Tenancy.Open(company)
	if err != nil {
		return nil, err
	}
	list, err := schema.Columns(conn.Context(ctx), table)
	if err != nil {
		return nil, err
	}

	out := make([]columnInfo, len(list))
	for i, c := range list {
		out[i] = columnInfo{Name: c.Name, Type: c.Type, Nullable: c.Nullable}
	}

	return out, nil
}

type columnInfo struct {
	Name     string
	Type     string
	Nullable bool
}
