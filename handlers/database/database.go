// Package database is where the superadmin sees the tables of a company's
// database and makes new ones.
package database

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/schema"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"zemperlead/bread"
	"zemperlead/models"
	"zemperlead/services"
)

// Scope says which company's database to look at.
type Scope struct {
	Tenant string `json:"tenant"`
}

func (f *Scope) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Tenant, rule.Max(60)))
}

// Column is what the screen shows of a column.
type Column struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Nullable bool   `json:"nullable"`
}

// Table is a table of the company with its columns, its rows and its BREAD.
type Table struct {
	Name    string   `json:"name"`
	Columns []Column `json:"columns"`
	Rows    int      `json:"rows"`
	BreadID *int64   `json:"bread_id"`
}

// Index lists the companies and the tables of the one chosen, which is the
// first one until another is picked: the tables are the same in all of them.
func Index(r *web.Request) *web.Response {
	scope, err := r.Query[Scope]()
	if err != nil {
		return web.Fail(err)
	}

	companies, err := model.Query[models.Tenant]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	page := inertia.Props{
		"tenants": companies, "selected": nil, "tables": []Table{},
		// Changing a table writes a migration, which only works where the source is.
		"schema_editable": services.From(r).MigrationsDir != "", "companies": len(companies),
	}
	if len(companies) == 0 {
		return inertia.Render("Database/Index", page)
	}

	chosen := companies[0]
	for _, company := range companies {
		if company.Slug == scope.Tenant {
			chosen = company
		}
	}

	conn, err := services.From(r).Tenancy.Open(chosen)
	if err != nil {
		return web.Fail(err)
	}
	tables, err := describe(conn.Context(r.Context()))
	if err != nil {
		return web.Fail(err)
	}
	page["selected"], page["tables"] = chosen.Slug, tables

	return inertia.Render("Database/Index", page)
}

func describe(ctx context.Context) ([]Table, error) {
	statuses, err := bread.Tables(ctx)
	if err != nil {
		return nil, err
	}

	out := []Table{}
	for _, status := range statuses {
		columns, err := schema.Columns(ctx, status.Name)
		if err != nil {
			return nil, err
		}
		rows, err := db.Table(status.Name).Count(ctx)
		if err != nil {
			return nil, err
		}

		table := Table{Name: status.Name, Rows: rows, BreadID: status.BreadID, Columns: []Column{}}
		for _, column := range columns {
			table.Columns = append(table.Columns, Column{Name: column.Name, Type: column.Type, Nullable: column.Nullable})
		}
		out = append(out, table)
	}

	return out, nil
}
