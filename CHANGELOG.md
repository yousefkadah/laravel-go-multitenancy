# Changelog

All notable changes to this package are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the package
follows [Semantic Versioning](https://semver.org/) (0.x: minor versions may
break).

## [0.1.0] - 2026-12-03

First release, for `go.laravel.com` v0.1.

### Added

- `tenancy.Install`: one call that registers the package, its central
  migrations (`tenants`, `domains`), commands, jobs, cache store, and routes.
- Tenants with custom or UUIDv7 IDs, JSON `data`, and domains; `Find`,
  `FindByDomain`, `All`, `Create`, `Update`, `Delete`, `AddDomain`,
  `RemoveDomain`.
- Identification by domain, subdomain, domain-or-subdomain, path, request
  data (header, query), and Origin header; central domains,
  `PreventAccessFromCentralDomains`, `CentralDomainsOnly`,
  `PreventAccessFromUnwantedDomains`, `Universal`, early identification, a
  resolver cache, and a `TrustHosts` that trusts tenant domains.
- Bootstrappers: database (per-tenant connection pools bound to the
  context), cache (prefixed default store with tenant-only flush),
  filesystem (`tenancy.Storage`), queue (tenant carried into jobs), redis
  (`tenancy.RedisKey`), plus custom bootstrappers.
- Database managers for SQLite, PostgreSQL (database or schema per tenant),
  MySQL, and MariaDB, with per-tenant name, connection, credential, and host
  overrides.
- Lifecycle pipeline (create → migrate → seed, delete → drop), synchronous
  or queued, and the shared event set.
- `tenants:queue-work`, a worker that runs every job in its tenant, and
  `tenancy.TenantAware` for Laravel's `queue:work`.
- Single-database tenancy: `BelongsToTenant`, `Query`, `Scope`, `Find`,
  `ScopeThrough`, tenant-scoped `Unique` and `Exists` rules.
- Commands: `tenancy:install`, `tenants:list`, `tenants:create`,
  `tenants:delete`, `tenants:migrate`, `tenants:migrate-fresh`,
  `tenants:rollback`, `tenants:seed`, `tenants:run`, `tenants:down`,
  `tenants:up`, `tenants:pending-create`, `tenants:pending-clear`,
  `tenants:domains`, with `--tenants`, `--skip-failing`, and `--parallel`.
- Features: impersonation, tenant assets, maintenance mode, pending tenants,
  cross-domain redirects, tenant URLs, `Setting`.
- `tenancytest` helpers for application tests.

[0.1.0]: https://github.com/yousefkadah/laravel-go-multitenancy/releases/tag/v0.1.0
