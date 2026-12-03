package identification

import (
	"context"
	"net/url"
	"strings"

	"go.laravel.com/web"

	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// OriginResolver resolves the host of the request's Origin header as a
// domain or subdomain.
type OriginResolver struct {
	Hosts DomainOrSubdomainResolver
}

// Identifier is the Origin header's host.
func (OriginResolver) Identifier(r *web.Request) (string, error) {
	origin, err := url.Parse(r.Header.Get("Origin"))
	if err != nil || origin.Hostname() == "" {
		return "", &tenant.NotFoundError{By: "origin", Value: r.Header.Get("Origin")}
	}

	return strings.ToLower(origin.Hostname()), nil
}

// Resolve returns the tenant whose subdomain or domain host is.
func (o OriginResolver) Resolve(ctx context.Context, host string) (*tenant.Tenant, error) {
	return o.Hosts.Resolve(ctx, host)
}

// InitializeTenancyByOriginHeader identifies the tenant by the host of the
// request's Origin header, such as for a single-page application on the
// tenant's domain that calls a shared API host.
type InitializeTenancyByOriginHeader struct{}

// Handle identifies the tenant.
func (InitializeTenancyByOriginHeader) Handle(r *web.Request, next web.Next) *web.Response {
	return From(r).Handle(r, next, Origin)
}
