package tenancy

import (
	"context"

	"zemperlead/models"
)

type contextKey struct{}

// With returns a context that carries tenant as the current one.
func With(ctx context.Context, tenant models.Tenant) context.Context {
	return context.WithValue(ctx, contextKey{}, tenant)
}

// Current returns the tenant that the request's host names. It reports false
// on the central site.
func Current(ctx context.Context) (models.Tenant, bool) {
	tenant, ok := ctx.Value(contextKey{}).(models.Tenant)

	return tenant, ok
}
