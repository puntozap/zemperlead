// Package tenants holds the middleware that points each request at its
// tenant's database.
package tenants

import (
	"net/http"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"zemperlead/models"
	"zemperlead/services"
	"zemperlead/tenancy"
)

// Identify reads the tenant from the request's subdomain and runs the rest of
// the request on that tenant's database. The bare domain is the central site,
// and any other host is a 404. It must run before the session loads the user,
// so it belongs in the global middleware.
type Identify struct{}

func (Identify) Handle(r *web.Request, next web.Next) *web.Response {
	manager := services.From(r).Tenancy
	host := strings.ToLower(r.Hostname())
	domain := strings.ToLower(manager.Domain())

	if host == domain {
		return next(r)
	}

	slug, ok := strings.CutSuffix(host, "."+domain)
	if !ok || !tenancy.ValidSlug(slug) {
		return web.Abort(http.StatusNotFound)
	}

	tenant, err := model.Query[models.Tenant]().WhereEq("slug", slug).WhereEq("active", true).First(r)
	if err != nil {
		return web.Fail(err)
	}

	conn, err := manager.Open(tenant)
	if err != nil {
		return web.Fail(err)
	}

	return next(r.WithContext(tenancy.With(conn.Context(r.Context()), tenant)))
}
