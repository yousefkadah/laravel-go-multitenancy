package tenancy

import (
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/yousefkadah/laravel-go-multitenancy/features/universal"
	"github.com/yousefkadah/laravel-go-multitenancy/identification"
)

// IdentificationStrategy is how a request names its tenant. See
// [identification.Strategy].
type IdentificationStrategy = identification.Strategy

// The built-in identification strategies, for Config.Identification.
const (
	ByDomain            = identification.Domain
	BySubdomain         = identification.Subdomain
	ByDomainOrSubdomain = identification.DomainOrSubdomain
	ByPath              = identification.Path
	ByRequestData       = identification.RequestData
	ByOrigin            = identification.Origin
)

// The middleware of the identification folder, so route files import one
// path.
type (
	InitializeTenancyByDomain            = identification.InitializeTenancyByDomain
	InitializeTenancyBySubdomain         = identification.InitializeTenancyBySubdomain
	InitializeTenancyByDomainOrSubdomain = identification.InitializeTenancyByDomainOrSubdomain
	InitializeTenancyByPath              = identification.InitializeTenancyByPath
	InitializeTenancyByRequestData       = identification.InitializeTenancyByRequestData
	InitializeTenancyByOriginHeader      = identification.InitializeTenancyByOriginHeader
	PreventAccessFromCentralDomains      = identification.PreventAccessFromCentralDomains
	CentralDomainsOnly                   = identification.CentralDomainsOnly
	PreventAccessFromUnwantedDomains     = identification.PreventAccessFromUnwantedDomains
	ScopeSessions                        = identification.ScopeSessions
	TrustHosts                           = identification.TrustHosts
	// Universal makes a route work both centrally and for tenants. See
	// [universal.Universal].
	Universal = universal.Universal
	// Resolver finds the tenant of a request. See [identification.Resolver].
	Resolver = identification.Resolver
	// CachedResolver caches another resolver's lookups. Make one with
	// identification.Cached. See [identification.CachedResolver].
	CachedResolver = identification.CachedResolver
	// TenantNotFoundHandler renders requests whose tenant couldn't be
	// identified. See [identification.TenantNotFoundHandler].
	TenantNotFoundHandler = identification.TenantNotFoundHandler
)

// Identification errors usable with errors.Is.
var (
	// ErrTenantCouldNotBeIdentified matches every *identification.Error.
	ErrTenantCouldNotBeIdentified = identification.ErrCouldNotIdentify
	// ErrCentralDomainAccess is the 404 a route answers with on the wrong
	// kind of domain.
	ErrCentralDomainAccess = identification.ErrCentralDomainAccess
)

// Routes returns a router whose routes identify their tenant with the
// identification middleware given (InitializeTenancyByDomainOrSubdomain when
// none is) and refuse central domains, for applications that register tenant
// routes in their own route files instead of Config.TenantRoutes:
//
//	func Web(route *routing.Router, cfg *config.Config) {
//		tenant := tenancy.Routes(route)
//		tenant.Get("/dashboard", dashboard.Show)
//	}
func Routes(route *routing.Router, identify ...web.Middleware) *routing.Router {
	if len(identify) == 0 {
		identify = []web.Middleware{identification.InitializeTenancyByDomainOrSubdomain{}}
	}

	return route.Middleware(append(identify, identification.PreventAccessFromCentralDomains{})...)
}

// CentralRoutes returns a router whose routes answer only on central
// domains.
func CentralRoutes(route *routing.Router) *routing.Router {
	return route.Middleware(identification.CentralDomainsOnly{})
}
