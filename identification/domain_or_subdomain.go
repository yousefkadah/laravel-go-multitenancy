package identification

import (
	"context"
	"strings"

	"go.laravel.com/web"

	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// DomainOrSubdomainResolver resolves a host as a subdomain of a central
// domain, or else as a full domain.
type DomainOrSubdomainResolver struct {
	Tenants        Finder
	CentralDomains []string
}

// Identifier is the request's host.
func (DomainOrSubdomainResolver) Identifier(r *web.Request) (string, error) {
	return strings.ToLower(r.Hostname()), nil
}

// Resolve returns the tenant whose subdomain or domain host is.
func (d DomainOrSubdomainResolver) Resolve(ctx context.Context, host string) (*tenant.Tenant, error) {
	if label, ok := SubdomainOf(host, d.CentralDomains); ok {
		return d.Tenants.FindByDomain(ctx, label)
	}

	return d.Tenants.FindByDomain(ctx, host)
}

// InitializeTenancyByDomainOrSubdomain identifies the tenant by subdomain on
// hosts under a central domain, and by full domain on every other host. It's
// the default identification of tenancy.Config.TenantRoutes.
type InitializeTenancyByDomainOrSubdomain struct{}

// Handle identifies the tenant.
func (InitializeTenancyByDomainOrSubdomain) Handle(r *web.Request, next web.Next) *web.Response {
	return From(r).Handle(r, next, DomainOrSubdomain)
}
