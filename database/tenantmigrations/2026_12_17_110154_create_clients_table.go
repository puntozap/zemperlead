package tenantmigrations

import (
	"context"

	"go.laravel.com/schema"
)

// createClientsTable creates the "clients" table, made from the superadmin's screen.
func createClientsTable(ctx context.Context) error {
	return schema.Create(ctx, "clients", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(255).Nullable()
		table.String("dni").Length(255).Nullable()
		table.Timestamps()
	})
}
