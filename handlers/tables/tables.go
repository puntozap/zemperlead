// Package tables is where the superadmin makes a new table for every company:
// the table is created now and its migration is left in the code.
package tables

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/schema"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"zemperlead/bread"
	"zemperlead/models"
	"zemperlead/services"
	"zemperlead/tables"
)

// Create shows the form.
func Create(r *web.Request) *web.Response {
	services := services.From(r)
	props := inertia.Props{
		"enabled":   services.MigrationsDir != "",
		"types":     tables.Types,
		"tables":    []string{},
		"companies": 0,
	}

	if services.MigrationsDir != "" {
		_, common, companies, err := inventory(r)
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
		props["tables"], props["companies"] = append([]string{"users"}, names...), len(companies)
	}

	return inertia.Render("Tables/Create", props)
}

// Store creates the table in every company and writes its migration.
func Store(r *web.Request) *web.Response {
	dir := services.From(r).MigrationsDir
	if dir == "" {
		return web.Abort(404)
	}

	def, err := r.JSON[tables.Definition]()
	if err != nil {
		return web.Fail(err)
	}

	taken, common, companies, err := inventory(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(companies) == 0 {
		return web.InvalidErrors(fail("name", "Crea primero una empresa."))
	}

	if invalid := tables.Check(def, taken, common); len(invalid) > 0 {
		return web.InvalidErrors(invalid)
	}

	migration, err := tables.NewMigration(def, time.Now())
	if err != nil {
		return web.Fail(err)
	}
	migration, err = tables.Distinct(dir, migration)
	if err != nil {
		return web.Fail(err)
	}
	if err := tables.Free(dir, migration); err != nil {
		return web.InvalidErrors(fail("name", "No se puede crear la migración: "+err.Error()+"."))
	}

	if err := tables.Apply(r.Context(), services.From(r).Tenancy, companies, def, migration.Name); err != nil {
		return web.InvalidErrors(fail("name", "No se pudo crear la tabla "+err.Error()))
	}

	if _, err := tables.Write(dir, migration); err != nil {
		tables.Undo(r.Context(), services.From(r).Tenancy, companies, def, migration.Name)

		return web.Fail(errors.New("la tabla se deshizo porque no se pudo escribir la migración: " + err.Error()))
	}

	inertia.Flash(r, "toast", "Tabla «"+def.Name+"» creada en "+plural(len(companies))+". Migración: "+migration.Name+".")

	return web.Redirect("/breads")
}

func plural(n int) string {
	if n == 1 {
		return "1 empresa"
	}

	return strconv.Itoa(n) + " empresas"
}

// inventory says which tables the companies have: the ones in any of them, and
// the ones in all of them.
func inventory(r *web.Request) (taken, common map[string]bool, companies []models.Tenant, err error) {
	companies, err = model.Query[models.Tenant]().OrderBy("name").Get(r)
	if err != nil {
		return nil, nil, nil, err
	}

	taken, common = map[string]bool{}, map[string]bool{}
	for i, company := range companies {
		names, err := tablesOf(r.Context(), r, company)
		if err != nil {
			return nil, nil, nil, err
		}

		here := map[string]bool{}
		for _, name := range names {
			taken[name], here[name] = true, true
		}
		if i == 0 {
			common = here

			continue
		}
		for name := range common {
			if !here[name] {
				delete(common, name)
			}
		}
	}

	return taken, common, companies, nil
}

func tablesOf(ctx context.Context, r *web.Request, company models.Tenant) ([]string, error) {
	conn, err := services.From(r).Tenancy.Open(company)
	if err != nil {
		return nil, err
	}
	list, err := schema.Tables(conn.Context(ctx))
	if err != nil {
		return nil, err
	}

	names := make([]string, len(list))
	for i, table := range list {
		names[i] = table.Name
	}

	return names, nil
}

func fail(key, message string) validation.Errors {
	var errs validation.Errors
	errs.Add(key, message)

	return errs
}

// Destroy drops a table from every company and writes the migration. It can't
// be undone, so the checks all happen before the first drop.
func Destroy(r *web.Request) *web.Response {
	dir := services.From(r).MigrationsDir
	if dir == "" {
		return web.Abort(404)
	}

	rem, err := r.JSON[tables.TableRemoval]()
	if err != nil {
		return web.Fail(err)
	}

	_, common, companies, err := inventory(r)
	if err != nil {
		return web.Fail(err)
	}
	if invalid := tables.CheckTableRemoval(rem, common); len(invalid) > 0 {
		return web.InvalidErrors(invalid)
	}

	manager := services.From(r).Tenancy
	blockers, err := tables.TableBlockers(r.Context(), manager, companies, rem)
	if err != nil {
		return web.Fail(err)
	}
	if len(blockers) > 0 {
		return web.InvalidErrors(fail("table", tables.Joined(blockers)))
	}

	migration, err := tables.NewTableRemovalMigration(rem, time.Now())
	if err != nil {
		return web.Fail(err)
	}
	migration, err = tables.Distinct(dir, migration)
	if err != nil {
		return web.Fail(err)
	}
	if err := tables.Free(dir, migration); err != nil {
		return web.InvalidErrors(fail("table", "No se puede crear la migración: "+err.Error()+"."))
	}

	done, err := tables.ApplyTableRemoval(r.Context(), manager, companies, rem, migration.Name)
	if err != nil && done == 0 {
		return web.InvalidErrors(fail("table", "No se pudo eliminar la tabla "+err.Error()))
	}
	if _, werr := tables.Write(dir, migration); werr != nil {
		return web.Fail(errors.New("la tabla ya se eliminó pero no se pudo escribir la migración: " + werr.Error()))
	}
	if err != nil {
		return web.InvalidErrors(fail("table", "La tabla se eliminó en "+plural(done)+" y falló después "+err.Error()+" Ejecuta «tenant:migrate» para terminar."))
	}

	inertia.Flash(r, "toast", "Tabla «"+rem.Table+"» eliminada en "+plural(len(companies))+". Migración: "+migration.Name+".")

	return web.Redirect("/database")
}
