// Package registrations lets anyone open a company from the central site.
package registrations

import (
	"errors"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/web"

	"zemperlead/services"
	"zemperlead/tenants"
)

// perHour bounds how many companies one connection may open: each one creates
// a database, so an open form would otherwise let anyone fill the server.
const perHour = 3

func Create(*web.Request) *web.Response {
	return inertia.Render("Auth/Register", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[tenants.Signup]()
	if err != nil {
		return web.Fail(err)
	}

	manager := services.From(r).Tenancy
	if invalid := tenants.CheckSlug(r, manager, form.Slug); invalid != nil {
		return web.InvalidErrors(invalid)
	}

	limit := rate.PerHour(perHour)
	key := "register|" + r.IP()
	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("slug", "Se crearon demasiadas empresas desde esta conexión. Inténtalo más tarde."))
		}

		return web.Fail(err)
	}
	_ = rate.Hit(r, key, limit)

	tenant, err := tenants.Register(r, manager, tenants.NewTenant{
		Name: strings.TrimSpace(form.Name), Slug: form.Slug,
		AdminName: strings.TrimSpace(form.AdminName), AdminEmail: form.AdminEmail, AdminPassword: form.AdminPassword,
	})
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Location(tenants.CompanyURL(r, tenant.Slug) + "/auth/login")
}
