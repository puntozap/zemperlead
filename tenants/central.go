package tenants

import (
	"net/http"

	"go.laravel.com/web"

	"zemperlead/tenancy"
)

// RequireCentral answers 404 inside a tenant, for pages that only the
// superadmin of the central site may reach.
type RequireCentral struct{}

func (RequireCentral) Handle(r *web.Request, next web.Next) *web.Response {
	if _, inTenant := tenancy.Current(r); inTenant {
		return web.Abort(http.StatusNotFound)
	}

	return next(r)
}
