package tables

import (
	"context"
	"fmt"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/schema"

	"zemperlead/database/tenantmigrations"
	"zemperlead/models"
	"zemperlead/tenancy"
)

// step is what a migration does in one company's database.
type step func(ctx context.Context) error

// Apply creates the table in every company's database, now: the running app
// doesn't know the migration yet (it is compiled in on the next build), so it
// is given to the migrator here. Each database records it under the same name
// the file will have, which is what stops the next `tenant:migrate` from
// running it a second time. If one company fails, the ones already done are
// put back.
func Apply(ctx context.Context, manager *tenancy.Manager, companies []models.Tenant, def Definition, name string) error {
	return apply(ctx, manager, companies, name,
		func(ctx context.Context) error { return schema.Create(ctx, def.Name, def.Build) },
		dropTable(def.Name))
}

// ApplyAddition adds the columns to the table in every company, the same way.
func ApplyAddition(ctx context.Context, manager *tenancy.Manager, companies []models.Tenant, add Addition, name string) error {
	return apply(ctx, manager, companies, name,
		func(ctx context.Context) error { return schema.Alter(ctx, add.Table, add.Build) },
		dropColumns(add))
}

func apply(ctx context.Context, manager *tenancy.Manager, companies []models.Tenant, name string, up, down step) error {
	migration := db.Migration{Name: name, Run: up}
	all := append(slices.Clone(tenantmigrations.All), migration)

	var done []*db.DB
	for _, company := range companies {
		conn, err := manager.Open(company)
		if err == nil {
			_, err = db.Migrator{DB: conn, Migrations: all}.Migrate(ctx)
		}
		if err != nil {
			remove(ctx, done, name, down)

			return fmt.Errorf("en la empresa %q: %w", company.Name, err)
		}
		done = append(done, conn)
	}

	return nil
}

// Undo puts back what Apply did, in every company that ran the migration.
func Undo(ctx context.Context, manager *tenancy.Manager, companies []models.Tenant, def Definition, name string) {
	undo(ctx, manager, companies, name, dropTable(def.Name))
}

// UndoAddition puts back what ApplyAddition did.
func UndoAddition(ctx context.Context, manager *tenancy.Manager, companies []models.Tenant, add Addition, name string) {
	undo(ctx, manager, companies, name, dropColumns(add))
}

func undo(ctx context.Context, manager *tenancy.Manager, companies []models.Tenant, name string, down step) {
	var conns []*db.DB
	for _, company := range companies {
		if conn, err := manager.Open(company); err == nil {
			conns = append(conns, conn)
		}
	}

	remove(ctx, conns, name, down)
}

func dropTable(table string) step {
	return func(ctx context.Context) error { return schema.DropIfExists(ctx, table) }
}

func dropColumns(add Addition) step {
	return func(ctx context.Context) error {
		return schema.Alter(ctx, add.Table, func(table *schema.Blueprint) { table.DropColumn(add.names()...) })
	}
}

// remove reverts the migration in the databases that ran it, and forgets it,
// on a best effort basis. A database with no record of it is left alone: what
// is there was not made by this call.
func remove(ctx context.Context, conns []*db.DB, name string, down step) {
	for _, conn := range conns {
		records := db.Table("migrations").On(conn).Where("migration", "=", name)
		if ran, err := records.Exists(ctx); err != nil || !ran {
			continue
		}
		_ = down(conn.Context(ctx))
		_, _ = records.Delete(ctx)
	}
}
