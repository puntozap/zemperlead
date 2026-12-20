package tenantmigrations

import (
	"context"

	"go.laravel.com/schema"
)

// addClientsIdToClientsTable adds columns to the "clients" table, made from the superadmin's screen.
func addClientsIdToClientsTable(ctx context.Context) error {
	return schema.Alter(ctx, "clients", func(table *schema.Blueprint) {
		table.Integer("clients_id")
	})
}
