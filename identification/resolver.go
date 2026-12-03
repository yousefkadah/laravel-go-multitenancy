package identification

import (
	"context"

	"go.laravel.com/web"

	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// Resolver finds the tenant of a request in two steps, so the second can
// be cached: Identifier reads what names the tenant in the request, and
// Resolve looks the tenant up by it. Implement it, and register it under
// a [Strategy] in tenancy.Config.Resolvers, to identify tenants another
// way, such as by API key.
type Resolver interface {
	// Identifier returns what names the tenant in r, such as its host.
	Identifier(r *web.Request) (string, error)
	// Resolve returns the tenant that identifier names.
	Resolve(ctx context.Context, identifier string) (*tenant.Tenant, error)
}

// Finder looks tenants up, such as a tenant.Repository.
type Finder interface {
	Find(ctx context.Context, id string) (*tenant.Tenant, error)
	FindByDomain(ctx context.Context, domain string) (*tenant.Tenant, error)
}

// Registry maps strategies to their resolvers.
type Registry map[Strategy]Resolver

// Options configure the built-in resolvers.
type Options struct {
	// Tenants looks tenants up.
	Tenants Finder
	// CentralDomains are the hosts of the central application.
	CentralDomains []string
	// Header and QueryParameter are read by RequestData.
	Header, QueryParameter string
	// PathParameter is read by Path.
	PathParameter string
}

// DefaultResolvers returns the built-in resolvers.
func DefaultResolvers(o Options) Registry {
	hosts := DomainOrSubdomainResolver{Tenants: o.Tenants, CentralDomains: o.CentralDomains}

	return Registry{
		Domain:            DomainResolver{Tenants: o.Tenants},
		Subdomain:         SubdomainResolver{Tenants: o.Tenants, CentralDomains: o.CentralDomains},
		DomainOrSubdomain: hosts,
		Path:              PathResolver{Tenants: o.Tenants, Parameter: o.PathParameter},
		RequestData:       RequestDataResolver{Tenants: o.Tenants, Header: o.Header, QueryParameter: o.QueryParameter},
		Origin:            OriginResolver{Hosts: hosts},
	}
}

// findID returns the tenant with id, refusing IDs that can't be tenant IDs
// before they reach the database.
func findID(ctx context.Context, tenants Finder, id string) (*tenant.Tenant, error) {
	if !tenant.ValidID(id) {
		return nil, &tenant.NotFoundError{By: "id", Value: id}
	}

	return tenants.Find(ctx, id)
}
