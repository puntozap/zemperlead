package tenants

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"zemperlead/models"
	"zemperlead/tenancy"
)

// MinPasswordLength is the shortest password a company's first administrator may have.
const MinPasswordLength = 8

// Signup is the form that opens a company, for the superadmin's panel and for
// the public registration alike.
type Signup struct {
	Name          string `json:"name"`
	Slug          string `json:"slug"`
	AdminName     string `json:"admin_name"`
	AdminEmail    string `json:"admin_email" transform:"lowercase"`
	AdminPassword string `json:"admin_password"`
}

func (f *Signup) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(80)),
		rule.Field(&f.Slug, rule.Required),
		rule.Field(&f.AdminName, rule.Max(60)),
		rule.Field(&f.AdminEmail, rule.Required, rule.Email),
		rule.Field(&f.AdminPassword, rule.Required, rule.Min(MinPasswordLength)),
	)
}

// CheckSlug rejects a subdomain that is badly formed, reserved, taken, or
// whose database already exists on the server.
func CheckSlug(ctx context.Context, manager *tenancy.Manager, slug string) validation.Errors {
	var invalid validation.Errors

	switch {
	case !tenancy.ValidSlug(slug):
		invalid.Add("slug", "Usa minúsculas, números y guiones, empezando por una letra (2 a 31 caracteres).")

		return invalid
	case tenancy.Reserved(slug):
		invalid.Add("slug", "Ese subdominio está reservado. Elige otro.")

		return invalid
	}

	taken, err := model.Query[models.Tenant]().WhereEq("slug", slug).Exists(ctx)
	if err != nil {
		invalid.Add("slug", "No se pudo comprobar el subdominio.")

		return invalid
	}
	if taken {
		invalid.Add("slug", "Ya existe una empresa con ese subdominio.")

		return invalid
	}

	exists, err := manager.DatabaseExists(ctx, manager.DatabaseName(slug))
	if err != nil || exists {
		invalid.Add("slug", "No se puede usar ese subdominio: su base de datos ya existe.")

		return invalid
	}

	return nil
}
