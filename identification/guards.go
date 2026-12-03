package identification

import (
	"net/http"

	"go.laravel.com/web"

	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// PreventAccessFromCentralDomains answers 404 on central domains, so tenant
// routes never run centrally. tenancy.Config.TenantRoutes include it.
type PreventAccessFromCentralDomains struct{}

// Handle refuses central domains.
func (PreventAccessFromCentralDomains) Handle(r *web.Request, next web.Next) *web.Response {
	if From(r).IsCentral(r.Hostname()) {
		return web.Fail(ErrCentralDomainAccess)
	}

	return next(r)
}

// CentralDomainsOnly answers 404 on every host that isn't a central domain,
// so central routes never run on a tenant's domain.
// tenancy.Config.CentralRoutes include it.
type CentralDomainsOnly struct{}

// Handle refuses every host but the central domains.
func (CentralDomainsOnly) Handle(r *web.Request, next web.Next) *web.Response {
	if !From(r).IsCentral(r.Hostname()) {
		return web.Fail(ErrCentralDomainAccess)
	}

	return next(r)
}

// PreventAccessFromUnwantedDomains answers 404 on hosts that are neither a
// central domain nor a tenant's domain, such as a stale DNS record pointing
// at your servers.
type PreventAccessFromUnwantedDomains struct{}

// Handle refuses unknown hosts.
func (PreventAccessFromUnwantedDomains) Handle(r *web.Request, next web.Next) *web.Response {
	s := From(r)
	host := r.Hostname()
	if s.IsCentral(host) || tenant.Initialized(r) {
		return next(r)
	}
	if _, err := s.ResolveHost(r, host); err != nil {
		return web.Abort(http.StatusNotFound)
	}

	return next(r)
}
