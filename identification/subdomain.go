package identification

import (
	"context"
	"strings"

	"go.laravel.com/web"

	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// SubdomainOf returns the label of host under one of centralDomains, such
// as acme for acme.example.com.
func SubdomainOf(host string, centralDomains []string) (string, bool) {
	host = strings.ToLower(host)
	for _, central := range centralDomains {
		if label, ok := strings.CutSuffix(host, "."+central); ok && label != "" && !strings.Contains(label, ".") {
			return label, true
		}
	}

	return "", false
}

// SubdomainResolver resolves the label in front of a central domain, such
// as acme in acme.example.com, in the domains table.
type SubdomainResolver struct {
	Tenants        Finder
	CentralDomains []string
}

// Identifier is the request's host.
func (SubdomainResolver) Identifier(r *web.Request) (string, error) {
	return strings.ToLower(r.Hostname()), nil
}

// Resolve returns the tenant whose subdomain label starts host.
func (s SubdomainResolver) Resolve(ctx context.Context, host string) (*tenant.Tenant, error) {
	label, ok := SubdomainOf(host, s.CentralDomains)
	if !ok {
		return nil, &tenant.NotFoundError{By: "subdomain", Value: host}
	}

	return s.Tenants.FindByDomain(ctx, label)
}

// InitializeTenancyBySubdomain identifies the tenant by the label in front
// of a central domain, such as acme in acme.example.com.
type InitializeTenancyBySubdomain struct{}

// Handle identifies the tenant.
func (InitializeTenancyBySubdomain) Handle(r *web.Request, next web.Next) *web.Response {
	return From(r).Handle(r, next, Subdomain)
}
