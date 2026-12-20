package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// A company's colors, as the JSON package theme reads. Null is the default theme.
func addThemeToTenantsTable(ctx context.Context) error {
	return schema.Alter(ctx, "tenants", func(table *schema.Blueprint) {
		table.Text("theme").Nullable()
	})
}
