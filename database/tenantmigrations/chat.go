package tenantmigrations

import (
	"context"

	"go.laravel.com/schema"

	"zemperlead/rbac"
)

// createChatMessagesTable keeps each user's conversation with the assistant.
func createChatMessagesTable(ctx context.Context) error {
	return schema.Create(ctx, "chat_messages", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.String("role").Length(10)
		table.Text("content")
		table.Timestamps()
		table.Index("user_id", "id")
	})
}

// grantChatPermissions gives every role a row for the chat, so it shows in the
// matrix: the protected role may use it and the rest start without.
func grantChatPermissions(ctx context.Context) error {
	return rbac.SeedDefaultRoles(ctx)
}
