package policies

import (
	"context"

	"go.laravel.com/auth"

	"zemperlead/models"
	"zemperlead/rbac"
	"zemperlead/tenancy"
)

// Can allows action on resource when the user's role says so. Only the
// superadmin signs in on the central site, where there are no roles, so it
// may do everything there.
func Can(resource string, action rbac.Action) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if _, inTenant := tenancy.Current(ctx); !inTenant {
			return nil
		}

		allowed, err := rbac.AllowsUser(ctx, user, resource, action)
		if err != nil {
			return err
		}
		if !allowed {
			return denied()
		}

		return nil
	}
}

func denied() error {
	return auth.Deny("No tienes permiso para esta acción.")
}
