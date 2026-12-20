package tenantmigrations

import (
	"context"

	"go.laravel.com/schema"
)

// createProfessionsTable creates the "professions" table, made from the superadmin's screen.
func createProfessionsTable(ctx context.Context) error {
	return schema.Create(ctx, "professions", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(255).Nullable()
		table.Timestamps()
	})
}
