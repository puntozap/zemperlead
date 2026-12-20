package tenantmigrations

import (
	"context"

	"zemperlead/bread"
	"zemperlead/schemautil"
)

// dropClientIdFromProfessionsTable2 drops the "client_id" column of "professions", made from the superadmin's screen.
// The data in it is lost: there is nothing to undo it with.
func dropClientIdFromProfessionsTable2(ctx context.Context) error {
	if err := bread.ForgetColumn(ctx, "professions", "client_id"); err != nil {
		return err
	}

	return schemautil.DropColumn(ctx, "professions", "client_id")
}
