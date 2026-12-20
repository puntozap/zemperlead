package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	//"go.laravel.com/db/postgres"
	"go.laravel.com/db/mysql"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"zemperlead/commands"
	_ "zemperlead/custom"
	"zemperlead/database/migrations"
	"zemperlead/database/schema"
	"zemperlead/database/seeders"
	"zemperlead/jobs"
	"zemperlead/listeners"
	"zemperlead/menu"
	"zemperlead/models"
	"zemperlead/rbac"
	"zemperlead/resources"
	"zemperlead/routes"
	"zemperlead/services"
	"zemperlead/tenancy"
	"zemperlead/tenants"
	"zemperlead/theme"
)

func Options() laravel.Options {
	return laravel.Options{
		Configure: configure,
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Global.Append(tenants.Identify{})

			m.Web.Append(auth.Session[models.User]{})
			m.Web.Append(tenants.BoundToSession{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{mysql.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

// configure names the central database so sessions, cache, and queues stay
// there while a request's queries run on its tenant's database.
func configure(cfg *config.Config, env *config.Env) {
	cfg.Database.Connections = map[string]config.Connection{
		"central": {URL: env.String("DATABASE_URL", "")},
	}
}

func share(r *web.Request) (inertia.Props, error) {
	var user any
	if u := models.CurrentUser(r); u != nil {
		user = inertia.Props{"id": u.ID, "name": u.Name, "email": u.Email}
	}

	permissions, err := sharedPermissions(r)
	if err != nil {
		return nil, err
	}

	sidebar, err := sharedMenu(r)
	if err != nil {
		return nil, err
	}

	var company any
	tenant, inTenant := tenancy.Current(r)
	palette := theme.Default()
	if inTenant {
		company = inertia.Props{"name": tenant.Name, "slug": tenant.Slug, "ai": tenant.AIEnabled, "form_columns": tenant.Columns()}
		palette = theme.Parse(tenant.Theme)
	}

	return inertia.Props{
		"name":    config.From(r).App.Name,
		"status":  r.Session().Get("status"),
		"auth":    inertia.Props{"user": user, "permissions": permissions},
		"menu":    sidebar,
		"central": !inTenant,
		"tenant":  company,
		"theme":   palette,
	}, nil
}

// sharedMenu is the sidebar for the signed-in user: the tenant's own menu in a
// tenant, a fixed one on the central site, and nothing for guests.
func sharedMenu(r *web.Request) ([]menu.Node, error) {
	user := models.CurrentUser(r)
	if user == nil {
		return []menu.Node{}, nil
	}
	tenant, inTenant := tenancy.Current(r)
	if !inTenant {
		return menu.WithBrand(menu.Central(), theme.Default().Accent), nil
	}

	nodes, err := menu.Visible(r, user)
	if err != nil {
		return nil, err
	}

	return menu.WithBrand(nodes, theme.Parse(tenant.Theme).Accent), nil
}

// sharedPermissions tells the pages what the user's role allows, by resource.
func sharedPermissions(r *web.Request) (map[string][]rbac.Action, error) {
	shared := map[string][]rbac.Action{}

	user := models.CurrentUser(r)
	if _, inTenant := tenancy.Current(r); user == nil || !inTenant {
		return shared, nil
	}

	ids, err := rbac.RoleIDs(r, user)
	if err != nil {
		return nil, err
	}
	matrix, err := rbac.MatrixFor(r, ids)
	if err != nil {
		return nil, err
	}
	for resource, actions := range matrix {
		if len(actions) > 0 {
			shared[resource] = actions
		}
	}

	return shared, nil
}
