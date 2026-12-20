// Package tenants is the superadmin's panel for opening and managing companies.
package tenants

import (
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"zemperlead/models"
	"zemperlead/services"
	"zemperlead/tenants"
	"zemperlead/theme"
)

// UpdateTenant is the company's name, whether it is on, and its colors. A
// color left empty is the default one.
type UpdateTenant struct {
	Name   string `json:"name"`
	Active bool   `json:"active"`
	// FormColumns is 1 or 2; left out (0), the company keeps what it has.
	FormColumns int `json:"form_columns"`

	Accent         string `json:"accent"`
	LightPanel     string `json:"light_panel"`
	LightShell     string `json:"light_shell"`
	LightBorder    string `json:"light_border"`
	LightText      string `json:"light_text"`
	DarkBackground string `json:"dark_background"`
	DarkCard       string `json:"dark_card"`
	DarkShell      string `json:"dark_shell"`
	DarkBorder     string `json:"dark_border"`
	DarkText       string `json:"dark_text"`
}

func (f *UpdateTenant) colors() map[string]string {
	return map[string]string{
		"accent": f.Accent, "light_panel": f.LightPanel, "light_shell": f.LightShell, "light_border": f.LightBorder,
		"light_text": f.LightText, "dark_background": f.DarkBackground, "dark_card": f.DarkCard, "dark_shell": f.DarkShell,
		"dark_border": f.DarkBorder, "dark_text": f.DarkText,
	}
}

func (f *UpdateTenant) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(80)),
		rule.Field(&f.FormColumns, rule.In(0, 1, 2)),
	)
}

func Index(r *web.Request) *web.Response {
	rows, err := model.Query[models.Tenant]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Tenants/Index", inertia.Props{"tenants": rows})
}

func Create(*web.Request) *web.Response {
	return inertia.Render("Tenants/Create", inertia.Props{})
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

	_, err = tenants.Register(r, manager, tenants.NewTenant{
		Name: strings.TrimSpace(form.Name), Slug: form.Slug,
		AdminName: strings.TrimSpace(form.AdminName), AdminEmail: form.AdminEmail, AdminPassword: form.AdminPassword,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Empresa «"+strings.TrimSpace(form.Name)+"» creada.")

	return web.RedirectRoute("tenants.index")
}

func Edit(r *web.Request) *web.Response {
	tenant, err := model.FromRoute[models.Tenant](r, "tenant")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Tenants/Edit", inertia.Props{"tenant": tenant, "palette": theme.Parse(tenant.Theme), "defaults": theme.Default()})
}

// Update renames a tenant or switches it on or off. Its slug stays: it is the
// subdomain and the name of its database.
func Update(r *web.Request) *web.Response {
	tenant, err := model.FromRoute[models.Tenant](r, "tenant")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateTenant]()
	if err != nil {
		return web.Fail(err)
	}

	palette, invalid := theme.FromForm(form.colors())
	if invalid != nil {
		return web.InvalidErrors(invalid)
	}

	columns := form.FormColumns
	if columns == 0 {
		columns = tenant.Columns()
	}

	values := db.Values{"name": strings.TrimSpace(form.Name), "active": form.Active, "theme": theme.Encode(palette), "form_columns": columns}
	if err := model.Update(r, &tenant, values); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Empresa «"+strings.TrimSpace(form.Name)+"» guardada.")

	return web.RedirectRoute("tenants.index")
}
