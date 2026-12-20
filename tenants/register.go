package tenants

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"zemperlead/models"
	"zemperlead/rbac"
	"zemperlead/tenancy"
)

// NewTenant is what it takes to open a company. Without an AdminEmail the
// tenant starts with no users.
type NewTenant struct {
	Name, Slug                           string
	AdminName, AdminEmail, AdminPassword string
}

// Register creates the tenant's database, with its default roles and menu,
// and its first administrator. If the administrator can't be created, nothing
// of the tenant is left behind.
func Register(ctx context.Context, manager *tenancy.Manager, in NewTenant) (models.Tenant, error) {
	tenant, err := manager.Provision(ctx, in.Name, in.Slug)
	if err != nil {
		return models.Tenant{}, err
	}
	if in.AdminEmail == "" {
		return tenant, nil
	}

	if err := createAdmin(ctx, manager, tenant, in); err != nil {
		rollback := errors.Join(model.Delete(ctx, &tenant), manager.DropDatabase(ctx, tenant.Database))

		return models.Tenant{}, errors.Join(fmt.Errorf("no se pudo crear el primer usuario: %w", err), rollback)
	}

	return tenant, nil
}

func createAdmin(ctx context.Context, manager *tenancy.Manager, tenant models.Tenant, in NewTenant) error {
	conn, err := manager.Open(tenant)
	if err != nil {
		return err
	}
	tenantCtx := conn.Context(ctx)

	password, err := hash.Make(tenantCtx, in.AdminPassword)
	if err != nil {
		return err
	}

	role, err := model.Query[models.Role]().WhereEq("slug", rbac.ProtectedSlug).First(tenantCtx)
	if err != nil {
		return fmt.Errorf("falta el rol de administrador: %w", err)
	}

	name := in.AdminName
	if name == "" {
		name = "Administrador"
	}

	admin := models.User{Name: name, Email: in.AdminEmail, Password: password, RoleID: &role.ID, EmailVerifiedAt: new(date.Now(tenantCtx))}

	return model.Create(tenantCtx, &admin)
}
