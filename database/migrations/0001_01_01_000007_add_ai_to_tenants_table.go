package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// A company's assistant settings: the model, the instructions and the provider's
// key, as one encrypted value. Null is no assistant.
func addAIToTenantsTable(ctx context.Context) error {
	return schema.Alter(ctx, "tenants", func(table *schema.Blueprint) {
		table.Text("ai").Nullable()
	})
}
