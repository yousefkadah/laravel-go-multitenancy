# Laravel Go Multitenancy

[![CI](https://github.com/yousefkadah/laravel-go-multitenancy/actions/workflows/ci.yml/badge.svg)](https://github.com/yousefkadah/laravel-go-multitenancy/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/yousefkadah/laravel-go-multitenancy.svg)](https://pkg.go.dev/github.com/yousefkadah/laravel-go-multitenancy)
[![Docs](https://img.shields.io/badge/docs-yousefkadah.github.io-00ADD8)](https://yousefkadah.github.io/laravel-go-multitenancy/)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE.md)

Automatic multi-tenancy for [Laravel Go](https://laravel.com/go/docs) applications,
in the spirit of [stancl/tenancy](https://tenancyforlaravel.com) for PHP.

Install it, put your tenant routes in one place, and the rest of your code —
models, the query builder, raw `db` calls, transactions, the cache, queued
jobs, listeners, logs, and console commands — runs against the current
tenant without you passing a tenant ID anywhere.

> **Community package.** It is not affiliated with or endorsed by Laravel.
> **Beta.** Laravel Go is 0.x, and so is this package: expect breaking changes
> before 1.0.

**Documentation:** https://yousefkadah.github.io/laravel-go-multitenancy/ ·
**Sibling package for Laravel Rust:** [laravel-rust-multitenancy](https://yousefkadah.github.io/laravel-rust-multitenancy/)
(same tables, environment variables, commands, and event names, so a Go
service and a Rust service can share one tenant registry).

## Contents

- [Install](#install)
- [Quickstart](#quickstart)
- [What's automatic](#whats-automatic)
- [Configuration](#configuration)
- [Identification](#identification)
- [Bootstrappers](#bootstrappers)
- [Tenant databases](#tenant-databases)
- [Single-database tenancy](#single-database-tenancy)
- [Lifecycle and events](#lifecycle-and-events)
- [Console commands](#console-commands)
- [Features](#features)
- [Architecture and extending](#architecture-and-extending)
- [Testing](#testing)
- [Feature matrix and comparison with stancl/tenancy](#feature-matrix-and-comparison-with-stancltenancy)
- [Roadmap](#roadmap)

## Install

```sh
go get github.com/yousefkadah/laravel-go-multitenancy
```

Wrap your options with `tenancy.Install(options)` in `bootstrap/app.go` (see
below), then scaffold the tenant files:

```sh
go run . tenancy:install   # creates routes/tenant.go and database/migrations/tenant
```

Requires Go 1.27 and `go.laravel.com` v0.1.

## Quickstart

Wrap your application's options with `tenancy.Install`, and hand it your
tenant routes and tenant migrations:

```go
// bootstrap/app.go
import (
	tenancy "github.com/yousefkadah/laravel-go-multitenancy"

	"app/database/migrations/tenant"
	"app/routes"
)

func Options() laravel.Options {
	return tenancy.Install(laravel.Options{
		Routes:     laravel.Routes{Web: routes.Web, API: routes.API},
		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All, // central migrations
		// ...
	}, func(cfg *tenancy.Config) {
		cfg.TenantRoutes = routes.Tenant      // run on tenant domains
		cfg.CentralRoutes = routes.Central    // run only on the central domain
		cfg.TenantMigrations = tenant.All     // run in every tenant database
	})
}
```

Tenant routes are ordinary Laravel Go routes. Nothing in them mentions the
tenant:

```go
// routes/tenant.go
func Tenant(route *routing.Router, cfg *config.Config) {
	route.Get("/projects", func(r *web.Request) *web.Response {
		projects, err := model.Query[models.Project]().Get(r) // this tenant's database
		if err != nil {
			return web.Fail(err)
		}
		cache.Put(r, "last-visit", time.Now(), time.Hour) // this tenant's cache keys
		queue.Dispatch(r, jobs.RecountProjects{})         // runs in this tenant
		return web.JSON(projects)
	})
}

// routes/central.go
func Central(route *routing.Router, cfg *config.Config) {
	route.Post("/signup", func(r *web.Request) *web.Response {
		acme, err := tenancy.From(r).Create(r, tenancy.NewTenant{
			ID:      r.FormValue("company"),            // or leave empty for a UUIDv7
			Domains: []string{r.FormValue("company")}, // acme → acme.<central domain>
		})
		if err != nil {
			return web.Fail(err)
		}
		return tenancy.RedirectToTenant(r, acme, "/projects")
	})
}
```

Then:

```sh
go run . migrate                                # creates the tenants and domains tables
go run . tenants:create acme --domain=acme.localhost
go run . serve                                  # http://acme.localhost:8000/projects
go run . tenants:queue-work                     # instead of queue:work
```

Creating a tenant creates its database, runs `TenantMigrations` in it, and
(optionally) runs `TenantSeeders`. Deleting it drops the database.

## What's automatic

✅ automatic · ⚠️ one manual step · ❌ not yet

| Area | | How |
|---|---|---|
| Identifying the tenant on tenant routes | ✅ | `Config.TenantRoutes` get identification attached |
| Central routes only on the central domain | ✅ | `Config.CentralRoutes` are bound to it |
| Models, query builder, raw `db`, transactions | ✅ | the tenant's connection is bound to the request context |
| Central tables from inside a tenant | ✅ | `tenancy.Central(ctx)` when you want them |
| Cache (default store) | ✅ | keys prefixed `tenant_<id>_`; `cache.Flush` forgets only the tenant's keys |
| Other named cache stores | ⚠️ | only the default store is wrapped |
| Queued jobs on the sync queue | ✅ | they run in the request's context |
| Queued jobs, mail, notifications, listeners on a worker | ✅ | run `tenants:queue-work` instead of `queue:work` |
| …on Laravel's own `queue:work` | ⚠️ | embed `tenancy.TenantAware` in the job |
| Workflows | ✅ | steps run in the tenant that started the run, with `tenants:queue-work` or the sync queue |
| Events and synchronous listeners | ✅ | the context flows through |
| Logs | ✅ | every line logged with the context carries `tenant=<id>` |
| Sessions | ✅ | per domain by cookie; `ScopeSessions` on tenant routes for path/header identification |
| Console commands | ✅ | `tenants:run <any command>` runs it once per tenant |
| URL generation inside a tenant request | ✅ | Laravel Go roots URLs at the request's host |
| URL generation in jobs and commands | ⚠️ | `tenancy.TenantURL(ctx, path)` |
| Files | ⚠️ | `tenancy.Storage(ctx)` instead of `storage.From(ctx)` |
| Redis keys | ⚠️ | `tenancy.RedisKey(ctx, key)` |
| Per-tenant config values | ⚠️ | `tenancy.Setting(ctx, key, fallback)` |
| Single-database: filling `tenant_id` and guarding writes | ✅ | embed `tenancy.BelongsToTenant` |
| Single-database: filtering reads | ⚠️ | `tenancy.Query[M](ctx)` (Laravel Go has no global scopes) |
| Tenant migrations on create | ✅ | lifecycle pipeline |
| Rolling back tenant migrations | ⚠️ | Laravel Go migrations are forward-only: add `Config.TenantRollbacks` |
| Broadcasting channel and search index prefixes | ❌ | roadmap |

Why some rows are ⚠️: Laravel Go keeps the database connection in the
request context, which the package can swap, but it builds disks, named cache
stores, config, and the URL generator once per application. The package
wraps what it can reach (the default cache store, the connection, the
context's hidden values that queued jobs carry) and gives you a one-line
helper for the rest.

## Configuration

Every setting has an environment variable. Names and defaults are shared
with the Laravel Rust package.

| Variable | Default | |
|---|---|---|
| `TENANCY_CENTRAL_DOMAINS` | `localhost,127.0.0.1` | hosts of the central app; tenancy never starts on them |
| `TENANCY_BOOTSTRAPPERS` | `database,cache,filesystem,queue` | also `redis`; `session`, `log`, and `url` always run |
| `TENANCY_DB_PREFIX` | `tenant` | database name = prefix + ID + suffix |
| `TENANCY_DB_SUFFIX` | `""` (`.sqlite` on SQLite) | |
| `TENANCY_DB_TEMPLATE_CONNECTION` | default connection | connection tenant databases copy |
| `TENANCY_POSTGRES_MODE` | `database` | or `schema`: a schema per tenant in the central database |
| `TENANCY_CACHE_PREFIX` | `tenant_%tenant%_` | |
| `TENANCY_FILESYSTEM_SUFFIX` | `tenant%tenant%` | tenant directory on each disk |
| `TENANCY_HEADER` | `X-Tenant` | request-data identification |
| `TENANCY_QUERY_PARAMETER` | `tenant` | request-data identification |
| `TENANCY_PATH_PARAMETER` | `tenant` | path identification |
| `TENANCY_RESOLVER_CACHE_TTL` | `0` | seconds to cache host → tenant lookups |
| `TENANCY_CREATE_DATABASE` | `true` | lifecycle: create the database |
| `TENANCY_MIGRATE_DATABASE` | `true` | lifecycle: run tenant migrations |
| `TENANCY_SEED_DATABASE` | `false` | lifecycle: run tenant seeders |
| `TENANCY_DELETE_DATABASE` | `true` | lifecycle: drop the database on delete |
| `TENANCY_QUEUE_LIFECYCLE` | `false` | run the lifecycle in a queued job (`LifecycleMode`) |

A value that isn't one of the listed options, such as
`TENANCY_BOOTSTRAPPERS=databse`, stops the application at startup with a
message that names it.

Everything else lives on `tenancy.Config`, set in the function you pass to
`Install`: `TenantRoutes`, `TenantAPIRoutes`, `CentralRoutes`,
`TenantMigrations`, `TenantRollbacks`, `TenantSeeders`, `Identification` (a
strategy), `Resolvers`, `EarlyIdentification`, `NotFound`,
`ExtraBootstrappers`, `Database.Managers`, `ExtraSetUpJobs`,
`ExtraDeleteJobs`, `Repository`, `IDGenerator`, `MaxTenantConnections`
(100), `ConnectionsPerTenant` (5), `PendingCount` (5), and `Features`. See
the [configuration reference](https://yousefkadah.github.io/laravel-go-multitenancy/configuration).

## Identification

`Config.Identification` is the strategy tenant routes use to find their
tenant. Each strategy also has a middleware for routes you register
yourself.

| Strategy | Middleware | Finds the tenant by |
|---|---|---|
| `tenancy.ByDomainOrSubdomain` (default) | `InitializeTenancyByDomainOrSubdomain` | `acme.com` in the domains table, or `acme` for `acme.<central domain>` |
| `tenancy.ByDomain` | `InitializeTenancyByDomain` | the full host |
| `tenancy.BySubdomain` | `InitializeTenancyBySubdomain` | the label before a central domain |
| `tenancy.ByPath` | `InitializeTenancyByPath` | `/{tenant}/…`; tenant routes are prefixed for you |
| `tenancy.ByRequestData` | `InitializeTenancyByRequestData` | the `X-Tenant` header, then `?tenant=` |
| `tenancy.ByOrigin` | `InitializeTenancyByOriginHeader` | the `Origin` header's host (SPAs calling an API) |

```go
cfg.Identification = tenancy.ByPath
```

An unknown tenant is a 404. Change that with `Config.NotFound`. Also available:
`PreventAccessFromCentralDomains`, `CentralDomainsOnly`,
`PreventAccessFromUnwantedDomains`, `Universal{}` (a route that works on
central and tenant domains), and `EarlyIdentification` (identify in the
global middleware stack, before sessions start). With
`TrustTenantDomains` (on by default), Laravel's `TrustHosts` middleware also
trusts every domain in the domains table.

Each strategy is a `tenancy.Resolver`. Add your own, such as one that
identifies tenants by API key, with `Config.Resolvers`. Outside middleware,
`identification.From(ctx).ResolveHost(ctx, host)` finds a host's tenant.

## Bootstrappers

When a tenant is identified, `tenancy.Initialize` runs the bootstrappers:

- **database** binds the tenant's connection pool to the context, so
  `db.From(ctx)`, models, and transactions use it. Pools are cached (LRU,
  `MaxTenantConnections`) and closed when the tenant is deleted.
- **cache** prefixes every key of the default cache store.
- **filesystem** gives `tenancy.Storage(ctx)` and `tenancy.Disk(ctx, name)` a
  per-tenant directory (`tenant<id>/`), with paths that can't climb out.
- **queue** stores the tenant's ID in the context's hidden values, which
  Laravel Go carries into every job dispatched from it.
- **redis** enables `tenancy.RedisKey(ctx, key)`.

The **session**, **log** (`tenant=<id>` on every log line), and **url**
(`tenancy.TenantURL`) bootstrappers always run.

Add your own with `Config.ExtraBootstrappers`. Implement `Kind` and
`Bootstrap`, and `Revert` if it needs to undo something. A bootstrapper with
a built-in kind replaces the built-in one.

Run code as a tenant yourself with `tenancy.Initialize(ctx, tenant)`,
`tenancy.Run(ctx, tenant, fn)`, `tenancy.RunFor(ctx, id, fn)`,
`tenancy.RunForEach(ctx, ids, fn)`, and leave with `tenancy.End(ctx)`.
`tenancy.Current(ctx)`, `tenancy.ID(ctx)`, and `tenancy.Initialized(ctx)` tell
you where you are.

## Tenant databases

| URL scheme | Manager |
|---|---|
| `sqlite:` | a file beside the central database file |
| `postgres:` / `postgresql:` | a database per tenant, or a schema per tenant with `TENANCY_POSTGRES_MODE=schema` |
| `mysql:` / `mariadb:` | a database per tenant |

Per-tenant overrides live in the tenant's data: `tenancy_db_name`,
`tenancy_db_connection` (a connection to copy), `tenancy_db_username`,
`tenancy_db_password`, `tenancy_db_host`, `tenancy_db_url`, and
`tenancy_create_database: false` (the database exists already; the package
neither creates nor drops it). Database names are validated and identifiers
quoted; tenant IDs must match `^[A-Za-z0-9_-]{1,190}$`. Creating a tenant
whose database already exists fails with an error that matches
`errors.Is(err, tenancy.ErrDatabaseAlreadyExists)`. Add a database of your
own with `Config.Database.Managers`.

## Single-database tenancy

For tenants that share tables, turn the database bootstrapper off
(`TENANCY_BOOTSTRAPPERS=cache,filesystem,queue`), give tenant-owned tables a
`tenant_id` column, and embed `tenancy.BelongsToTenant`:

```go
type Project struct {
	ID int64 `json:"id"`
	tenancy.BelongsToTenant
	Name string `json:"name"`
}

model.Create(r, &Project{Name: "Rocket"})              // tenant_id filled in
projects, _ := tenancy.Query[Project](r).Get(r)        // only this tenant's rows
project, _ := tenancy.Find[Project](r, id)             // another tenant's row: not found
rule.Field(&f.Name, rule.Required, tenancy.Unique[Project]("name")) // unique per tenant
```

Updating or deleting another tenant's row fails with `ErrOtherTenant` (a
404). `tenancy.ScopeThrough[Comment](r, "post_id", "posts")` scopes models
that belong to a tenant through a parent.

## Lifecycle and events

`Create` → `TenantCreating`, `TenantCreated`, `DomainCreated`, then
`CreatingDatabase`/`DatabaseCreated`, `MigratingDatabase`/`DatabaseMigrated`,
`SeedingDatabase`/`DatabaseSeeded`. `Delete` → `TenantDeleting`,
`DeletingDatabase`/`DatabaseDeleted`, `DomainDeleted`, `TenantDeleted`.
Also `TenantUpdated`, `RollingBackDatabase`/`DatabaseRolledBack`,
`InitializingTenancy`/`TenancyInitialized`, `EndingTenancy`/`TenancyEnded`,
`TenantMaintenanceModeEnabled`/`Disabled`, and
`PendingTenantCreated`/`PendingTenantPulled`. Listen with `laravel.Listen`
like any other event. With `TENANCY_QUEUE_LIFECYCLE=true` the database work
runs in the `SetUpTenantDatabase` and `DeleteTenantDatabase` jobs. Add your
own steps, such as creating a billing customer, with `Config.ExtraSetUpJobs`
and `Config.ExtraDeleteJobs`.

## Console commands

| Command | |
|---|---|
| `tenancy:install` | create `routes/tenant.go`, `database/migrations/tenant`, and `.env.example` settings |
| `tenants:list [--pending]` | tenants, domains, status |
| `tenants:create [ID] --domain=… --data='{…}'` | create a tenant (and its database) |
| `tenants:delete ID… [--force]` | delete tenants and their databases |
| `tenants:migrate [--fresh] [--seed]` | run tenant migrations |
| `tenants:migrate-fresh [--seed]` | drop every tenant table and migrate |
| `tenants:rollback [--step=N]` | undo migrations with `Config.TenantRollbacks` |
| `tenants:seed [--class=a,b]` | run tenant seeders |
| `tenants:run COMMAND…` | run any command once per tenant, inside the tenant |
| `tenants:down [--message] [--retry] [--secret] [--allow]` / `tenants:up` | per-tenant maintenance mode |
| `tenants:pending-create [--count]` / `tenants:pending-clear [--older-than]` | pending-tenant pool |
| `tenants:domains [ID] [--add=…] [--remove=…]` | list, add, or remove domains |
| `tenants:queue-work [CONNECTION]` | a queue worker that runs every job in its tenant |

Per-tenant commands take `--tenants=a,b`, `--skip-failing`, and
`--parallel=N`.

## Features

Optional features go in `Config.Features`:

- `tenancy.Impersonation{Login: …}` — `t.ImpersonationURL(ctx, tenantID,
  userID, redirect)` from the central app returns a one-time link (60 s TTL)
  that signs the user in on the tenant's domain.
- `tenancy.TenantAssets{}` — serves each tenant's files at
  `/tenancy/assets/…`, with the `tenantAsset` template function.

Write your own by implementing `tenancy.Feature` (see
[ARCHITECTURE.md](ARCHITECTURE.md#a-feature)).

Always available: maintenance mode (`t.Down`, `t.Up`), pending tenants
(`t.CreatePending`, `t.PullPending`, `t.ClearPending`), `RedirectToTenant`,
`t.URL`, `GlobalAsset`, `Setting`, and the `tenant`/`tenantID` template
functions.

## Architecture and extending

The root package is the only import an application needs. Behind it, each
concern has its own folder, and each folder has one interface to plug into:

| Folder | Extension point |
|---|---|
| `tenant/` | `Repository` (`tenant.Cached` caches any repository), `IDGenerator` |
| `identification/` | `Resolver`, keyed by strategy (`CachedResolver` caches any resolver); `TenantNotFoundHandler` |
| `bootstrapper/` | `Bootstrapper`, keyed by kind |
| `database/` | `Manager`, keyed by driver |
| `lifecycle/` | `Job`, keyed by step |
| `features/<name>/` | `Feature` |
| `events/`, `singledb/`, `migrations/`, `internal/commands/`, `tenancytest/` | |

Strategies, kinds, drivers, steps, and statuses are typed enums with
`String`, `Valid`, and `Parse…`. Errors work with `errors.Is` and
`errors.As`, and carry their HTTP status. [ARCHITECTURE.md](ARCHITECTURE.md)
has the folder map, the request flow, and a recipe for each extension point.

## Testing

```go
import "github.com/yousefkadah/laravel-go-multitenancy/tenancytest"

func TestDashboard(t *testing.T) {
	client := tests.New(t)
	acme := tenancytest.Tenant(t, client, "acme", "acme.test") // deleted when the test ends

	client.Get(tenancytest.URL(t, client, acme, "/dashboard")).AssertOK()

	ctx := tenancytest.Context(t, client, acme)
	count, _ := db.Table("projects").Count(ctx) // acme's database
}
```

The package's own tests prove isolation on SQLite, and on PostgreSQL (both
modes) and MySQL when you point them at a server:

```sh
go test ./...
TENANCY_TEST_POSTGRES_URL='postgres://postgres:secret@127.0.0.1:5432/central?sslmode=disable' \
TENANCY_TEST_MYSQL_URL='mysql://root:secret@127.0.0.1:3306/central' go test ./...
TENANCY_TEST_DATABASE_URL='postgres://…/central' go test -p 1 ./...   # the whole suite on a server
```

## Feature matrix and comparison with stancl/tenancy

The concepts follow stancl/tenancy v3/v4; the code is written from scratch
for Laravel Go.

| stancl/tenancy | Here | |
|---|---|---|
| Tenant & Domain models, central migrations | ✅ | `tenancy.Tenant`, `tenancy.Domain` |
| Custom IDs / generated IDs | ✅ | UUIDv7 by default |
| Virtual attributes in `data` | ✅ | `Get`, `Set`, `String`, `Bool`, `Decode` |
| Domain / subdomain / path / request-data identification | ✅ | plus Origin header |
| Central domains, `PreventAccessFromCentralDomains`, unwanted domains | ✅ | |
| Cached resolvers | ✅ | in memory per process, forgotten on change |
| Early identification | ✅ | `EarlyIdentification` |
| `tenancy()->initialize/end/run`, `runForMultiple`, `central()` | ✅ | `Initialize`, `End`, `Run`, `RunForEach`, `Central` |
| Database bootstrapper | ✅ | |
| Cache bootstrapper | ✅ | default store |
| Filesystem bootstrapper | ⚠️ | `tenancy.Storage(ctx)` |
| Queue bootstrapper | ✅ | `tenants:queue-work`, or `TenantAware` |
| Redis bootstrapper | ⚠️ | `tenancy.RedisKey` |
| Session scoping | ✅ | `ScopeSessions` |
| Database managers: SQLite, PostgreSQL, PostgreSQL schema, MySQL | ✅ | tested against servers |
| MariaDB | ⚠️ | same manager as MySQL; not tested against a MariaDB server |
| Per-tenant DB name/connection/credentials, skip creation | ✅ | data keys |
| Lifecycle jobs (sync or queued) | ✅ | |
| Events | ✅ | same names as the Rust package |
| Tenant migrations, seeders | ✅ | |
| Rollback | ⚠️ | needs `Config.TenantRollbacks` |
| `BelongsToTenant`, `BelongsToPrimaryModel` | ⚠️ | `BelongsToTenant` + `Query`, `ScopeThrough` |
| Tenant-scoped `unique`/`exists` | ✅ | `tenancy.Unique`, `tenancy.Exists` |
| Testing helpers | ✅ | `tenancytest` |
| Tenant-aware URLs | ✅/⚠️ | in requests / `t.URL` elsewhere |
| Tenant assets, `tenant_asset`, `global_asset` | ✅ | `TenantAssets`, `Asset`, `GlobalAsset` |
| User impersonation | ✅ | |
| TenantConfig | ⚠️ | `tenancy.Setting` |
| CrossDomainRedirect | ✅ | `RedirectToTenant` |
| Universal routes | ✅ | `Universal{}` |
| Maintenance mode | ✅ | |
| Pending tenants | ✅ | |
| `--parallel`, `--skip-failing`, `migrate-fresh`, `tenancy:install` | ✅ | |
| Storage symlinks | ❌ | `TenantAssets` serves files instead |
| Resource syncing | ❌ | roadmap |
| PostgreSQL RLS, permission-controlled MySQL users | ❌ | roadmap |
| Broadcasting/search prefixes, per-tenant mail config, parallel testing | ❌ | roadmap |

## Roadmap

- Resource syncing between central and tenant databases.
- PostgreSQL row-level security for single-database tenancy (`tenants:rls`).
- Permission-controlled MySQL/PostgreSQL users per tenant.
- Broadcasting channel and search index prefixes.
- Tenant-aware disks and named cache stores, if Laravel Go exposes hooks for them.

See [CHANGELOG.md](CHANGELOG.md), [CONTRIBUTING.md](CONTRIBUTING.md), and
[SECURITY.md](SECURITY.md). MIT licensed.
