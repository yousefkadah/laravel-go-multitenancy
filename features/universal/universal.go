// Package universal makes routes work both centrally and for tenants.
package universal

import (
	"go.laravel.com/web"

	"github.com/yousefkadah/laravel-go-multitenancy/identification"
)

// Universal makes a route work both centrally and for tenants: on a central
// domain it runs centrally, and anywhere else it identifies the tenant with
// Identification (by default, by domain or subdomain):
//
//	route.Middleware(universal.Universal{}).Get("/pricing", pricing.Show)
type Universal struct {
	Identification web.Middleware
}

// Handle runs centrally on central domains and in the tenant elsewhere.
func (u Universal) Handle(r *web.Request, next web.Next) *web.Response {
	if identification.From(r).IsCentral(r.Hostname()) {
		return next(r)
	}
	id := u.Identification
	if id == nil {
		id = identification.InitializeTenancyByDomainOrSubdomain{}
	}

	return id.Handle(r, next)
}
