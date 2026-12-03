# Identification

Identification middleware finds the tenant of a request and initializes
tenancy for the rest of it. Pick one with `Config.Identification`; the package
attaches it to your tenant routes.

| Middleware | Finds the tenant by |
|---|---|
| `InitializeTenancyByDomainOrSubdomain` (default) | `acme.com` in the domains table, or `acme` for `acme.<central domain>` |
| `InitializeTenancyByDomain` | the full host |
| `InitializeTenancyBySubdomain` | the label in front of a central domain |
| `InitializeTenancyByPath` | the `{tenant}` route parameter: tenant routes are prefixed with `/{tenant}` |
| `InitializeTenancyByRequestData` | the `X-Tenant` header, then the `tenant` query parameter |
| `InitializeTenancyByOriginHeader` | the host of the `Origin` header, for single-page apps on another domain |

```go
tenancy.Install(options, func(cfg *tenancy.Config) {
	cfg.Identification = tenancy.InitializeTenancyByPath{}
	cfg.TenantRoutes = routes.Tenant // /acme/dashboard, /globex/dashboard, ...
})
```

The header, query parameter, and path parameter names come from
`TENANCY_HEADER`, `TENANCY_QUERY_PARAMETER`, and `TENANCY_PATH_PARAMETER`.

## When no tenant matches

An unknown tenant answers 404. Change that with `Config.OnFail`:

```go
cfg.OnFail = func(r *web.Request, err error) *web.Response {
	return web.Redirect("https://example.com/?unknown=" + r.Hostname())
}
```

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

## Resolving without middleware

```go
t := tenancy.From(ctx)
tenant, err := t.ResolveDomain(ctx, "acme.com")
tenant, err = t.ResolveSubdomain(ctx, "acme.example.com")
tenant, err = t.ResolveDomainOrSubdomain(ctx, host)
tenant, err = t.ResolveID(ctx, "acme")
```
