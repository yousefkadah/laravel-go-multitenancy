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
- One folder per concern (`tenant`, `identification`, `bootstrapper`,
  `database`, `lifecycle`, `events`, `singledb`, `features/<name>`,
  `migrations`, `internal/commands`), behind a root package that is the only
  import an application needs. See `ARCHITECTURE.md`.
- Typed enums with `String`, `Valid`, and `Parse…` (`IdentificationStrategy`,
  `BootstrapperKind`, `DatabaseDriver`, `PostgresMode`, `LifecycleStep`,
  `ExecutionMode`, `TenantStatus`). Environment values are parsed through
  them, so a typo fails at startup.
- Errors for `errors.Is` and `errors.As` (`ErrTenantNotFound`,
  `ErrTenantCouldNotBeIdentified`, `ErrCentralDomainAccess`,
  `ErrInvalidDatabaseName`, `ErrDatabaseAlreadyExists`, `ErrNotInitialized`,
  `ErrOtherTenant`, and their structs), each rendering with its HTTP status.
- Extension points, each an interface with a registry keyed by its enum:
  `Resolver` (`Config.Resolvers`), `Bootstrapper`
  (`Config.ExtraBootstrappers`), `DatabaseManager`
  (`Config.Database.Managers`), `LifecycleJob` (`Config.ExtraSetUpJobs`,
  `Config.ExtraDeleteJobs`), `TenantRepository` (`Config.Repository`),
  `IDGenerator` (`Config.IDGenerator`), `TenantNotFoundHandler`
  (`Config.NotFound`), and `Feature` (`Config.Features`); the
  `CachedResolver` and `CachedTenantRepository` decorators.
- Tenants with custom or UUIDv7 IDs, JSON `data`, and domains; `Find`,
  `FindByDomain`, `All`, `Create`, `Update`, `Delete`, `AddDomain`,
  `RemoveDomain`.
- Identification by domain, subdomain, domain-or-subdomain, path, request
  data (header, query), and Origin header; central domains,
  `PreventAccessFromCentralDomains`, `CentralDomainsOnly`,
  `PreventAccessFromUnwantedDomains`, `Universal`, early identification, a
  resolver cache, and a `TrustHosts` that trusts tenant domains.
  `Config.Identification` is a strategy, such as `tenancy.ByPath`.
- Bootstrappers: database (per-tenant connection pools bound to the
  context), cache (prefixed default store with tenant-only flush),
  filesystem (`tenancy.Storage`), queue (tenant carried into jobs), redis
  (`tenancy.RedisKey`), and the always-on session, log, and url
  (`tenancy.TenantURL`) bootstrappers, plus custom bootstrappers.
- Database managers for SQLite, PostgreSQL (database or schema per tenant),
  MySQL, and MariaDB, with per-tenant name, connection, credential, and host
  overrides.
- Lifecycle pipelines (create → migrate → seed, and delete → drop →
  remove domains), synchronous or queued, with steps of your own, and the
  shared event set.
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
