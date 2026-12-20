package tenantmigrations

import (
	"context"

	"go.laravel.com/schema"
)

// addCasadoToClientsTable adds columns to the "clients" table, made from the superadmin's screen.
func addCasadoToClientsTable(ctx context.Context) error {
	return schema.Alter(ctx, "clients", func(table *schema.Blueprint) {
		table.Boolean("casado").Default(false).Nullable()
	})
}
