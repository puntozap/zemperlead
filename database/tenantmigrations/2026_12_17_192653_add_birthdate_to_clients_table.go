package tenantmigrations

import (
	"context"

	"go.laravel.com/schema"
)

// addBirthdateToClientsTable adds columns to the "clients" table, made from the superadmin's screen.
func addBirthdateToClientsTable(ctx context.Context) error {
	return schema.Alter(ctx, "clients", func(table *schema.Blueprint) {
		table.Date("birthdate").Nullable()
	})
}
