package tenants

import (
	"net/http"

	"go.laravel.com/web"

	"zemperlead/tenancy"
)

// RequireTenant answers 404 on the central site, for pages whose tables only
// exist in a tenant's database.
type RequireTenant struct{}

func (RequireTenant) Handle(r *web.Request, next web.Next) *web.Response {
	if _, ok := tenancy.Current(r); !ok {
		return web.Abort(http.StatusNotFound)
	}

	return next(r)
}
