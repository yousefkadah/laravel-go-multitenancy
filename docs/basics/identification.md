# Identification

Identification finds the tenant of a request and initializes tenancy for
the rest of it. Pick a strategy with `Config.Identification`; the package
attaches its middleware to your tenant routes. Each strategy also has a
middleware for routes you register yourself.

| Strategy | Middleware | Finds the tenant by |
|---|---|---|
| `tenancy.ByDomainOrSubdomain` (default) | `InitializeTenancyByDomainOrSubdomain` | `acme.com` in the domains table, or `acme` for `acme.<central domain>` |
| `tenancy.ByDomain` | `InitializeTenancyByDomain` | the full host |
| `tenancy.BySubdomain` | `InitializeTenancyBySubdomain` | the label in front of a central domain |
| `tenancy.ByPath` | `InitializeTenancyByPath` | the `{tenant}` route parameter: tenant routes are prefixed with `/{tenant}` |
| `tenancy.ByRequestData` | `InitializeTenancyByRequestData` | the `X-Tenant` header, then the `tenant` query parameter |
| `tenancy.ByOrigin` | `InitializeTenancyByOriginHeader` | the host of the `Origin` header, for single-page apps on another domain |

```go
tenancy.Install(options, func(cfg *tenancy.Config) {
	cfg.Identification = tenancy.ByPath
	cfg.TenantRoutes = routes.Tenant // /acme/dashboard, /globex/dashboard, ...
})
```

The header, query parameter, and path parameter names come from
`TENANCY_HEADER`, `TENANCY_QUERY_PARAMETER`, and `TENANCY_PATH_PARAMETER`.

## When no tenant matches

An unknown tenant answers 404. Change that with `Config.NotFound`, which
takes any `tenancy.TenantNotFoundHandler`; `identification.NotFoundFunc`
turns a function into one:

```go
cfg.NotFound = identification.NotFoundFunc(func(r *web.Request, err error) *web.Response {
	return web.Redirect("https://example.com/?unknown=" + r.Hostname())
})
```

The error matches `errors.Is(err, tenancy.ErrTenantCouldNotBeIdentified)`,
and `errors.As` with `*identification.Error` tells you the strategy and what
the request named the tenant with.

## Guards

- `PreventAccessFromCentralDomains` answers 404 on central domains. Tenant
  routes get it automatically with host-based identification.
- `CentralDomainsOnly` answers 404 everywhere else. Central routes get it
  automatically.
- `PreventAccessFromUnwantedDomains` answers 404 for hosts that are neither
  central nor a tenant's.
- `TrustHosts` replaces Laravel's middleware of the same name and also trusts
  central subdomains and every domain in the domains table, so custom tenant
  domains work in production. Turn it off with `Config.TrustTenantDomains = false`.

## Early identification

With `Config.EarlyIdentification = true`, identification runs in the global
middleware stack, before sessions and routing. Every route on a tenant's
host then runs in the tenant, including routes you register yourself; unknown
hosts that aren't central get a 404.

## Cached resolvers

Set `TENANCY_RESOLVER_CACHE_TTL` (seconds) to cache host → tenant lookups in
memory. The package forgets a tenant's entries as soon as the tenant or its
domains change through it; other processes see changes within the TTL.

Caching is a decorator: `tenancy.CachedResolver` wraps any resolver,
including your own.

## Your own strategy

Each strategy is a `tenancy.Resolver` with two methods: `Identifier` reads
what names the tenant in the request, and `Resolve` looks the tenant up by
it. Register a resolver under a strategy name of your own and select it:

```go
tenancy.Install(options, func(cfg *tenancy.Config) {
	cfg.Resolvers = map[tenancy.IdentificationStrategy]tenancy.Resolver{"api_key": APIKeyResolver{}}
	cfg.Identification = "api_key"
})
```

For one route group, use `identification.ByStrategy{Strategy: "api_key"}` as
middleware. A resolver registered under a built-in strategy replaces the
built-in one. [Architecture & extending](/architecture#a-resolver-identify-tenants-another-way)
has a complete resolver.

## Resolving without middleware

```go
ident := identification.From(ctx)
tenant, err := ident.ResolveHost(ctx, "acme.example.com") // a domain or a subdomain
tenant, err = ident.Identify(r, tenancy.ByRequestData)    // any strategy, from a request
tenant, err = tenancy.From(ctx).FindByDomain(ctx, "acme.com")
tenant, err = tenancy.From(ctx).Find(ctx, "acme")
```
