package tenantmigrations

import (
	"context"

	"zemperlead/bread"
	"zemperlead/schemautil"
)

// dropClientsIdFromClientsTable drops the "clients_id" column of "clients", made from the superadmin's screen.
// The data in it is lost: there is nothing to undo it with.
func dropClientsIdFromClientsTable(ctx context.Context) error {
	if err := bread.ForgetColumn(ctx, "clients", "clients_id"); err != nil {
		return err
	}

	return schemautil.DropColumn(ctx, "clients", "clients_id")
}
