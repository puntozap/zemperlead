package commands

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/mail"
	"sort"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/model"

	"zemperlead/models"
	"zemperlead/services"
	"zemperlead/tenants"
)

const minAdminPasswordLength = 8

// TenantCreate registers a tenant, creates its database, and optionally its
// first user.
type TenantCreate struct {
	name, adminEmail, adminPassword string
}

func (*TenantCreate) Name() string        { return "tenant:create" }
func (*TenantCreate) Description() string { return "Create a tenant with its own database" }

func (*TenantCreate) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "SLUG", Description: "The tenant's subdomain, such as sol", Required: true}}
}

func (c *TenantCreate) Flags(flags *flag.FlagSet) {
	flags.StringVar(&c.name, "name", "", "The tenant's display `name` (defaults to the slug)")
	flags.StringVar(&c.adminEmail, "admin-email", "", "The `email` of the tenant's first user")
	flags.StringVar(&c.adminPassword, "admin-password", "", "The first user's `password`")
}

func (c *TenantCreate) Run(ctx context.Context, out *console.Console) error {
	slug := out.Args[0]

	if err := c.checkAdmin(); err != nil {
		return console.Usagef("%v", err)
	}

	name := c.name
	if name == "" {
		name = slug
	}

	tenant, err := tenants.Register(ctx, services.From(ctx).Tenancy, tenants.NewTenant{
		Name: name, Slug: slug, AdminEmail: c.adminEmail, AdminPassword: c.adminPassword,
	})
	if err != nil {
		return err
	}

	out.Stepf("Empresa %s creada con la base %s.", tenant.Slug, tenant.Database)
	if c.adminEmail != "" {
		out.Stepf("Usuario %s creado.", c.adminEmail)
	}

	return nil
}

func (c *TenantCreate) checkAdmin() error {
	if c.adminEmail == "" {
		if c.adminPassword != "" {
			return errors.New("--admin-password solo se usa junto con --admin-email")
		}

		return nil
	}

	if _, err := mail.ParseAddress(c.adminEmail); err != nil {
		return fmt.Errorf("--admin-email no es un correo válido: %q", c.adminEmail)
	}
	if len(c.adminPassword) < minAdminPasswordLength {
		return fmt.Errorf("--admin-password es obligatorio con --admin-email y debe tener al menos %d caracteres", minAdminPasswordLength)
	}

	return nil
}

// TenantMigrate applies the tenant migrations to every active tenant's
// database, or to one.
type TenantMigrate struct {
	slug string
}

func (*TenantMigrate) Name() string { return "tenant:migrate" }
func (*TenantMigrate) Description() string {
	return "Run the pending migrations on the tenants' databases"
}

func (c *TenantMigrate) Flags(flags *flag.FlagSet) {
	flags.StringVar(&c.slug, "slug", "", "Migrate only this tenant")
}

func (c *TenantMigrate) Run(ctx context.Context, out *console.Console) error {
	query := model.Query[models.Tenant]().WhereEq("active", true)
	if c.slug != "" {
		query = query.WhereEq("slug", c.slug)
	}

	tenants, err := query.Get(ctx)
	if err != nil {
		return err
	}
	if c.slug != "" && len(tenants) == 0 {
		return fmt.Errorf("no hay una empresa activa con el slug %q", c.slug)
	}

	sort.Slice(tenants, func(i, j int) bool { return tenants[i].Slug < tenants[j].Slug })

	manager := services.From(ctx).Tenancy

	var failed []error
	for _, tenant := range tenants {
		ran, err := manager.Migrate(ctx, tenant)
		if err != nil {
			out.Errorf("%s: %v", tenant.Slug, err)
			failed = append(failed, err)

			continue
		}

		out.Linef("%s: %d migraciones aplicadas", tenant.Slug, ran)
	}

	return errors.Join(failed...)
}
