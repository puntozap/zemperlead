package tenantmigrations

import (
	"context"

	"go.laravel.com/schema"

	"zemperlead/rbac"
)

func createRolesTable(ctx context.Context) error {
	return schema.Create(ctx, "roles", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("slug").Unique()
		table.Timestamps()
	})
}

func createPermissionsTable(ctx context.Context) error {
	return schema.Create(ctx, "permissions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("role_id").Constrained().CascadeOnDelete()
		table.String("resource")
		table.Boolean("can_browse").Default(false)
		table.Boolean("can_read").Default(false)
		table.Boolean("can_edit").Default(false)
		table.Boolean("can_add").Default(false)
		table.Boolean("can_delete").Default(false)
		table.Timestamps()
		table.Unique("role_id", "resource")
	})
}

func addRoleIDToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.ForeignID("role_id").Nullable().References("roles").NullOnDelete()
	})
}

func seedDefaultRoles(ctx context.Context) error {
	return rbac.SeedDefaultRoles(ctx)
}

// A user has one main role (users.role_id) and may hold more; what they may do
// is the union of all of them.
func createUserRolesTable(ctx context.Context) error {
	return schema.Create(ctx, "user_roles", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("role_id").Constrained().CascadeOnDelete()
		table.Timestamps()
		table.Unique("user_id", "role_id")
	})
}
