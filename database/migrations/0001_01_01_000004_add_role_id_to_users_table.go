package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// The central database has no roles: only the superadmin signs in there, and
// it may do everything. The column exists so models.User reads the same
// columns on every database.
func addRoleIDToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.ForeignID("role_id").Nullable()
	})
}
