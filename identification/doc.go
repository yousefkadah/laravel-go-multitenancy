// Package identification finds the tenant of a request and initializes
// tenancy for it.
//
// A [Resolver] turns a request into a tenant in two steps: Identifier
// reads what names the tenant (the host, a header, a path parameter), and
// Resolve looks the tenant up. There is one file per [Strategy], each with
// its resolver and its middleware: InitializeTenancyByDomain,
// InitializeTenancyBySubdomain, InitializeTenancyByDomainOrSubdomain,
// InitializeTenancyByPath, InitializeTenancyByRequestData, and
// InitializeTenancyByOriginHeader. [CachedResolver] wraps any resolver with
// an in-memory cache (TENANCY_RESOLVER_CACHE_TTL).
//
// The guards keep tenant and central routes apart:
// PreventAccessFromCentralDomains, CentralDomainsOnly, and
// PreventAccessFromUnwantedDomains. ScopeSessions keeps sessions with
// their tenant, TrustHosts trusts every tenant domain, and Early identifies
// the tenant before sessions start.
//
// The middleware reach the application's [Service], which the tenancy
// package builds and registers. Add a strategy of your own by implementing
// Resolver and registering it in tenancy.Config.Resolvers.
package identification
