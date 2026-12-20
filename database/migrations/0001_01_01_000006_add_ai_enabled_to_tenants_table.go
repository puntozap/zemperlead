package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Whether a company has an AI assistant, kept apart from its settings so every
// request can ask without decrypting anything.
func addAIEnabledToTenantsTable(ctx context.Context) error {
	return schema.Alter(ctx, "tenants", func(table *schema.Blueprint) {
		table.Boolean("ai_enabled").Default(false)
	})
}
