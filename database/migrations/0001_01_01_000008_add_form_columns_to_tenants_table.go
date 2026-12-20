package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// How many columns the forms of a company's BREAD screens have: one or two.
func addFormColumnsToTenantsTable(ctx context.Context) error {
	return schema.Alter(ctx, "tenants", func(table *schema.Blueprint) {
		table.TinyInteger("form_columns").Default(1)
	})
}
