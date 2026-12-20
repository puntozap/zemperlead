package migrations

import (
	"context"

	"go.laravel.com/schema"
	"go.laravel.com/session"
)

// CreateUsersTable también la usan las migraciones de cada empresa.
func CreateUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("email").Unique()
		table.Timestamp("email_verified_at").Nullable()
		table.String("password")
		table.RememberToken()
		table.Timestamps()
	})
}

func createUsersTable(ctx context.Context) error {
	if err := CreateUsersTable(ctx); err != nil {
		return err
	}

	return session.CreateTable(ctx)
}
