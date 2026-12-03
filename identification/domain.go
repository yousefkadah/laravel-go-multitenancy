package identification

import (
	"context"
	"strings"

	"go.laravel.com/web"

	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// DomainResolver resolves the request's full host, such as acme.com, in
// the domains table.
type DomainResolver struct {
	Tenants Finder
}

// Identifier is the request's host.
func (DomainResolver) Identifier(r *web.Request) (string, error) {
	return strings.ToLower(r.Hostname()), nil
}

// Resolve returns the tenant that owns the domain host.
func (d DomainResolver) Resolve(ctx context.Context, host string) (*tenant.Tenant, error) {
	return d.Tenants.FindByDomain(ctx, host)
}

// InitializeTenancyByDomain identifies the tenant by the request's full
// host, such as acme.com, in the domains table.
type InitializeTenancyByDomain struct{}

// Handle identifies the tenant.
func (InitializeTenancyByDomain) Handle(r *web.Request, next web.Next) *web.Response {
	return From(r).Handle(r, next, Domain)
}
