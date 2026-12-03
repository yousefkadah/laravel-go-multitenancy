package identification

import (
	"context"

	"go.laravel.com/web"

	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// PathResolver resolves the tenant ID in the route parameter Parameter,
// such as /{tenant}/dashboard.
type PathResolver struct {
	Tenants   Finder
	Parameter string
}

// Identifier is the route parameter's value.
func (p PathResolver) Identifier(r *web.Request) (string, error) {
	return r.PathValue(p.Parameter), nil
}

// Resolve returns the tenant with the ID id.
func (p PathResolver) Resolve(ctx context.Context, id string) (*tenant.Tenant, error) {
	return findID(ctx, p.Tenants, id)
}

// InitializeTenancyByPath identifies the tenant by its ID in a route
// parameter, TENANCY_PATH_PARAMETER, such as /{tenant}/dashboard.
type InitializeTenancyByPath struct{}

// Handle identifies the tenant.
func (InitializeTenancyByPath) Handle(r *web.Request, next web.Next) *web.Response {
	return From(r).Handle(r, next, Path)
}
