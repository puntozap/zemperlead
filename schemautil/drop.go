// Package schemautil holds what migrations written by the app share, so the
// generated code stays short.
package schemautil

import (
	"context"
	"slices"

	"go.laravel.com/schema"
)

// DropColumn drops column from table, and the foreign key on it first when it
// has one: the database refuses to drop a column a constraint still uses.
func DropColumn(ctx context.Context, table, column string) error {
	keys, err := schema.ForeignKeys(ctx, table)
	if err != nil {
		return err
	}

	return schema.Alter(ctx, table, func(blueprint *schema.Blueprint) {
		for _, key := range keys {
			if slices.Contains(key.Columns, column) {
				blueprint.DropForeign(key.Name)
			}
		}
		blueprint.DropColumn(column)
	})
}

// DropTable drops table, with the foreign keys it has on other tables.
func DropTable(ctx context.Context, table string) error {
	return schema.DropIfExists(ctx, table)
}
