package tenants

import (
	"go.laravel.com/web"

	"zemperlead/models"
	"zemperlead/tenancy"
)

// SessionKey holds the slug of the tenant a session logged in on, or "" for
// the central site.
const SessionKey = "tenant"

// BoundToSession ends a session that logged in on one tenant when it turns up
// on another. Every database numbers its users from 1, so without this a
// cookie sent to another tenant could load a different person's account. It
// flushes the session instead of calling auth.Logout, which would rotate the
// remember token of whoever holds that ID in this database.
type BoundToSession struct{}

func (BoundToSession) Handle(r *web.Request, next web.Next) *web.Response {
	if models.CurrentUser(r) == nil {
		return next(r)
	}

	// Our login always writes the mark, so a session with a user and no mark was
	// opened by the remember cookie, which this tenant's own database just
	// checked: it belongs here, and flushing it would loop to the login forever.
	if !r.Session().Has(SessionKey) {
		r.Session().Put(SessionKey, Slug(r))

		return next(r)
	}

	bound, _ := r.Session().Value[string](SessionKey)
	if bound != Slug(r) {
		r.Session().Flush()

		return web.Redirect("/auth/login")
	}

	return next(r)
}

// Slug returns the slug of the request's tenant, or "" on the central site.
func Slug(r *web.Request) string {
	tenant, _ := tenancy.Current(r)

	return tenant.Slug
}
