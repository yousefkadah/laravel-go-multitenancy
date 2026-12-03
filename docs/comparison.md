# Comparison with stancl/tenancy

[stancl/tenancy](https://tenancyforlaravel.com) is the reference multi-tenancy
package for Laravel in PHP. This package follows its concepts (v3 and v4) and
is written from scratch for Laravel Go. Where Laravel Go works differently, so
does the package.

✅ available · ⚠️ available with a manual step or a difference · ❌ not yet

## Core

| stancl/tenancy | Laravel Go Multitenancy | |
|---|---|---|
| Tenant and Domain models, central migrations | ✅ | `tenancy.Tenant`, `tenancy.Domain`; same tables as the Rust package |
| Custom or generated tenant IDs | ✅ | UUIDv7 by default |
| Virtual attributes in `data` | ✅ | `Get`, `Set`, `String`, `Bool`, `Decode` |
| Domain, subdomain, path, request-data identification | ✅ | plus the Origin header |
| Central domains | ✅ | |
| `PreventAccessFromCentralDomains`, `PreventAccessFromUnwantedDomains` | ✅ | |
| Cached resolvers | ✅ | in memory, forgotten on change |
| Early identification | ✅ | `Config.EarlyIdentification` |
| `tenancy()->initialize()`, `end()`, `run()`, `runForMultiple()`, `central()` | ✅ | `Initialize`, `End`, `Run`, `RunForEach`, `Central` |
| DatabaseTenancyBootstrapper | ✅ | |
| CacheTenancyBootstrapper | ✅ | the default store |
| FilesystemTenancyBootstrapper | ⚠️ | `tenancy.Storage(ctx)`: Laravel Go disks aren't per request |
| QueueTenancyBootstrapper | ✅ | `tenants:queue-work`, or `TenantAware` with `queue:work` |
| RedisTenancyBootstrapper | ⚠️ | `tenancy.RedisKey(ctx, key)` |
| Session scoping | ✅ | `ScopeSessions` |
| Log context | ✅ | `tenant=<id>` |
| Database managers: SQLite, MySQL, PostgreSQL, PostgreSQL schema | ✅ | tested against servers |
| MariaDB | ⚠️ | same manager as MySQL, not tested against a MariaDB server |
| Per-tenant database name, connection, credentials, host | ✅ | `tenancy_db_*` data keys |
| Skipping database creation | ✅ | `tenancy_create_database: false` |
| Lifecycle jobs, sync or queued | ✅ | |
| Events | ✅ | |
| Tenant migrations and seeders | ✅ | |
| `tenants:rollback` | ⚠️ | needs `Config.TenantRollbacks`: Laravel Go migrations are forward-only |
| `BelongsToTenant` | ⚠️ | writes automatic; reads through `tenancy.Query` (no global scopes in Laravel Go) |
| `BelongsToPrimaryModel` | ⚠️ | `tenancy.ScopeThrough` |
| Tenant-scoped `unique` / `exists` | ✅ | `tenancy.Unique`, `tenancy.Exists` |
| Testing helpers | ✅ | `tenancytest` |

## Features

| stancl/tenancy | Laravel Go Multitenancy | |
|---|---|---|
| Tenant-aware URL generation | ✅ / ⚠️ | automatic in requests; `t.URL` in jobs and commands |
| `tenant_asset()`, `global_asset()` | ✅ | `TenantAssets`, `Asset`, `GlobalAsset` |
| User impersonation | ✅ | |
| TenantConfig | ⚠️ | `tenancy.Setting` (config isn't per request in Laravel Go) |
| CrossDomainRedirect | ✅ | `tenancy.RedirectToTenant` |
| Universal routes | ✅ | `tenancy.Universal{}` |
| Maintenance mode | ✅ | |
| Pending tenants | ✅ | |
| `--parallel`, `--skip-failing`, `tenants:migrate-fresh`, `tenancy:install` | ✅ | |
| Storage symlinks | ❌ | not needed: `TenantAssets` serves files through a route |
| Resource syncing | ❌ | [roadmap](/roadmap) |
| PostgreSQL RLS, permission-controlled database users | ❌ | [roadmap](/roadmap) |
| Broadcasting and search prefixes, per-tenant mail config, parallel testing | ❌ | [roadmap](/roadmap) |

## Differences worth knowing

- Tenant code is the **context**: in Laravel Go everything takes a
  `context.Context` (a `*web.Request` is one), so "inside the tenant" means
  "using the context that tenancy initialized".
- Queue workers need **`tenants:queue-work`** (or `TenantAware`), because
  Laravel Go has no global job hook a package can use.
- A session presented to another tenant is **reset** rather than answered
  with 403.
