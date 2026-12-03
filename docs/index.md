---
layout: home

hero:
  name: Laravel Go Multitenancy
  text: Automatic multi-tenancy for Laravel Go
  tagline: No code changes — queries, cache, queued jobs, logs, and commands follow the current tenant on their own. A community package, not affiliated with or endorsed by Laravel.
  image:
    src: /logo.svg
    alt: Go Multitenancy
  actions:
    - theme: brand
      text: Get started
      link: /guide/introduction
    - theme: alt
      text: GitHub
      link: https://github.com/yousefkadah/laravel-go-multitenancy

features:
  - title: No tenant IDs in your code
    details: The tenant's database connection rides on the request context, so models, the query builder, raw db calls, and transactions just use it.
  - title: Every identification style
    details: Domains, subdomains, paths, headers, query strings, and Origin headers, with central domains kept apart.
  - title: Database per tenant, or one database
    details: SQLite, PostgreSQL (database or schema per tenant), MySQL, and MariaDB managers, or single-database tenancy with BelongsToTenant.
  - title: Jobs that remember their tenant
    details: Jobs dispatched in a tenant carry it, and tenants:queue-work runs each one back in its tenant, including queued mail and listeners.
  - title: The full lifecycle
    details: Creating a tenant creates, migrates, and seeds its database; deleting it drops it. Synchronously or on the queue, with events at every step.
  - title: Commands for every tenant
    details: tenants:migrate, tenants:seed, tenants:run for any command, maintenance mode, pending tenants, parallel runs.
---

## A tenant route, start to finish

```go
// bootstrap/app.go
func Options() laravel.Options {
	return tenancy.Install(laravel.Options{ /* your options */ }, func(cfg *tenancy.Config) {
		cfg.TenantRoutes = routes.Tenant
		cfg.TenantMigrations = tenant.All
	})
}

// routes/tenant.go: nothing here knows about tenants.
func Tenant(route *routing.Router, cfg *config.Config) {
	route.Get("/projects", func(r *web.Request) *web.Response {
		projects, err := model.Query[models.Project]().Get(r) // acme.com → acme's database
		if err != nil {
			return web.Fail(err)
		}
		queue.Dispatch(r, jobs.RecountProjects{}) // runs in acme's database too
		return web.JSON(projects)
	})
}
```

```sh
go run . tenants:create acme --domain=acme.com
```

Also available for Laravel Rust: [laravel-rust-multitenancy](https://yousefkadah.github.io/laravel-rust-multitenancy/),
with the same tables, environment variables, commands, and events, so services
in both languages can share one tenant registry.

<p class="community-notice">Community package — not affiliated with or endorsed by Laravel.</p>
