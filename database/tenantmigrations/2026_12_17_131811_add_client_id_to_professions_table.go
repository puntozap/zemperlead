package tenantmigrations

import (
	"context"

	"go.laravel.com/schema"
)

// addClientIdToProfessionsTable2 adds columns to the "professions" table, made from the superadmin's screen.
func addClientIdToProfessionsTable2(ctx context.Context) error {
	return schema.Alter(ctx, "professions", func(table *schema.Blueprint) {
		table.Integer("client_id").Nullable()
	})
}
