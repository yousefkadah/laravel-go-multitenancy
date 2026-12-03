package identification

import (
	"context"

	"go.laravel.com/web"

	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// RequestDataResolver resolves the tenant ID in the Header request header,
// or else in the QueryParameter query parameter.
type RequestDataResolver struct {
	Tenants        Finder
	Header         string
	QueryParameter string
}

// Identifier is the header's value, or the query parameter's.
func (d RequestDataResolver) Identifier(r *web.Request) (string, error) {
	id := r.Header.Get(d.Header)
	if id == "" && d.QueryParameter != "" {
		id = r.URL.Query().Get(d.QueryParameter)
	}
	if id == "" {
		return "", &tenant.NotFoundError{By: "request data", Value: ""}
	}

	return id, nil
}

// Resolve returns the tenant with the ID id.
func (d RequestDataResolver) Resolve(ctx context.Context, id string) (*tenant.Tenant, error) {
	return findID(ctx, d.Tenants, id)
}

// InitializeTenancyByRequestData identifies the tenant by its ID in the
// TENANCY_HEADER request header (X-Tenant), or else in the
// TENANCY_QUERY_PARAMETER query parameter (tenant), such as for an API used
// by a single-page application.
type InitializeTenancyByRequestData struct{}

// Handle identifies the tenant.
func (InitializeTenancyByRequestData) Handle(r *web.Request, next web.Next) *web.Response {
	return From(r).Handle(r, next, RequestData)
}
