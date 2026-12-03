# Central vs tenant routes

An application usually has two sets of routes:

- **central routes**: the marketing site, sign-up, and the admin area, on
  the central domains;
- **tenant routes**: the product itself, on each tenant's domain.

Hand them to the package and it attaches the right middleware:

```go
tenancy.Install(options, func(cfg *tenancy.Config) {
	cfg.CentralRoutes = routes.Central      // web group, first central domain only
	cfg.TenantRoutes = routes.Tenant        // web group, with identification
	cfg.TenantAPIRoutes = routes.TenantAPI  // api group, with identification
})
```

| | Middleware the package adds |
|---|---|
| `TenantRoutes` | `Config.Identification`, `PreventAccessFromCentralDomains`, `ScopeSessions` |
| `TenantAPIRoutes` | `Config.Identification`, `PreventAccessFromCentralDomains` |
| `CentralRoutes` | bound to the first of `TENANCY_CENTRAL_DOMAINS`, `CentralDomainsOnly` |

Central routes are bound to the central domain, so both sets can use the same
path: `/` on `example.com` is the landing page, and `/` on `acme.example.com`
is acme's dashboard.

::: tip
Only the **first** central domain gets the central routes. List your
production domain first, such as `TENANCY_CENTRAL_DOMAINS=example.com,localhost`,
or use `Universal{}` for routes that must answer on every host.
:::

With path or request-data identification the package doesn't add
`PreventAccessFromCentralDomains`, since those tenants are reached through
the central host. Path identification also prefixes every tenant route with
`/{tenant}`.

## Tenant routes in your own route files

If you'd rather keep everything in `routes.Web`, use `tenancy.Routes` and
`tenancy.CentralRoutes`:

```go
func Web(route *routing.Router, cfg *config.Config) {
	central := tenancy.CentralRoutes(route.Domain("example.com"))
	central.Get("/", landing.Show)

	tenant := tenancy.Routes(route) // or tenancy.Routes(route, tenancy.InitializeTenancyBySubdomain{})
	tenant.Get("/dashboard", dashboard.Show)
}
```

## Routes on both sides

A route in `Universal{}` runs in the tenant on a tenant's host and in the
central application on a central host. See [Universal routes](/features/universal-routes).
