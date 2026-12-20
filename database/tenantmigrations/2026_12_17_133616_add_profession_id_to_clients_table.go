package tenantmigrations

import (
	"context"

	"go.laravel.com/schema"
)

// addProfessionIdToClientsTable adds columns to the "clients" table, made from the superadmin's screen.
func addProfessionIdToClientsTable(ctx context.Context) error {
	return schema.Alter(ctx, "clients", func(table *schema.Blueprint) {
		table.Integer("profession_id").Nullable()
	})
}
