# Architecture

This page is for people who extend the package or work on it. Applications
import one path, `github.com/yousefkadah/laravel-go-multitenancy` (package
`tenancy`). Behind that path, each concern has its own folder, and each
folder has one interface you can plug into. Adding a resolver, bootstrapper,
database manager, lifecycle job, command, or feature means adding one file
(or one folder) and registering it. You never edit a large shared file.

## Folder map

| Folder | Package | What lives there | Extension point |
|---|---|---|---|
| `/` | `tenancy` | `Install`, `Config`, the `Tenancy` service, and thin wrappers and aliases for everything an application uses | `Config` |
| `tenant/` | `tenant` | `Tenant`, `Domain`, `Status`, the repository, the current-tenant context, ID rules and generators, typed errors | `tenant.Repository`, `tenant.IDGenerator` |
| `identification/` | `identification` | one file per strategy (resolver + middleware), the resolver cache, central-domain guards, early identification, session scoping, `TrustHosts` | `identification.Resolver`, `identification.TenantNotFoundHandler` |
| `bootstrapper/` | `bootstrapper` | one file per bootstrapper: database, cache, filesystem, queue, session, redis, log, url | `bootstrapper.Bootstrapper` (+ `Reverter`) |
| `database/` | `database` | database managers (`sqlite.go`, `postgres.go`, `postgres_schema.go`, `mysql.go`), name rules, the tenant connection pools | `database.Manager` |
| `lifecycle/` | `lifecycle` | the set-up and tear-down pipelines, one file per step, the queued jobs | `lifecycle.Job` |
| `events/` | `events` | the event structs, grouped by subject | |
| `singledb/` | `singledb` | single-database tenancy: `BelongsToTenant`, scopes, scoped validation rules | |
| `features/` | `features` | the `Feature` interface and the `Tenancy` interface features use | `features.Feature` |
| `features/<name>/` | one per feature | `impersonation`, `maintenance`, `pending`, `assets`, `settings`, `redirect`, `universal` | |
| `migrations/` | `migrations` | the central `tenants` and `domains` tables, the impersonation table | |
| `internal/commands/` | `commands` | one file per console command | (internal) |
| `internal/testapp/` | `testapp` | the application the package's own tests boot | (internal) |
| `tenancytest/` | `tenancytest` | helpers for your application's tests | |
| `examples/saas/` | `main` | a small application that uses the package (its own module) | |

The package names avoid Laravel Go's own (`db`, `cache`, `queue`, `storage`,
`session`), so an application never needs an import alias.

### Dependencies

```
                           tenancy  (root: composes everything)
    ┌───────────┬────────────┬──────────┬───────────┬──────────┬──────────────┬────────────┐
identification  bootstrapper  database  lifecycle   singledb   features/<name>  internal/commands
    │               │            │          │           │          │                 │
    └───────────────┴────────────┴────┬─────┴───────────┴──────────┴─────────────────┘
                                      ▼
                              events ──▶ tenant  (leaf: imports only Laravel Go)
```

- `tenant/` is the leaf. Every other folder may import it, and it imports
  nothing of the package.
- Subpackages never import the root. When they need something the root
  builds, they get it through one of three routes:
  - a service the root registers with Laravel, such as
    `identification.From(ctx)` or `lifecycle.From(ctx)`, found with
    `laravel.ServicesOf`;
  - a small interface that `*tenancy.Tenancy` implements, such as
    `features.Tenancy` or the commands' `Tenancy`;
  - a value carried in the context, such as `tenant.Current(ctx)` or
    `bootstrapper.Value[T](ctx, kind)`.
- The root's files are thin. They read `Config`, build each folder's
  service, register them, and re-export the everyday names as aliases
  (`type Tenant = tenant.Tenant`). An alias is the same type, so
  `tenancy.Tenant` and `tenant.Tenant` are interchangeable, and so are the
  event types in a listener.

## Request flow

```
request
  │
  ├─ TrustHosts            tenant domains count as trusted hosts
  ├─ Early (optional)      the same steps below, in the global stack
  │
  ├─ identification middleware            identification/service.go: Handle
  │    1. identify     Resolver.Identifier(r)      → "acme.example.com"
  │                    Resolver.Resolve(ctx, id)   → *tenant.Tenant
  │                    (CachedResolver in front when TENANCY_RESOLVER_CACHE_TTL > 0)
  │                    no tenant → Config.NotFound (404 by default)
  │    2. checks       maintenance mode            → 503 with Retry-After
  │    3. initialize   tenancy.Initialize          context.go
  │                    InitializingTenancy → tenant.WithCurrent(ctx, t)
  │    4. bootstrap    bootstrapper.Run, in order:
  │                    database → cache → filesystem → queue → session
  │                    → redis → log → url → Config.ExtraBootstrappers
  │                    each returns a copy of ctx → TenancyInitialized
  ├─ PreventAccessFromCentralDomains, ScopeSessions
  │
  ├─ handler             db.From(r), models, cache, queue.Dispatch, slog, urls.To…
  │                      all read the tenant from r's context
  │
  └─ end                 the request's context is dropped: there is no global
                         state to undo. Code that leaves a tenant within one
                         context (tenancy.End, RunForEach, tenants:run) calls
                         bootstrapper.Revert in reverse order, rebinds the
                         central database, and dispatches EndingTenancy and
                         TenancyEnded.
```

Everything tenant-specific lives in the context, never in globals. That is
why two requests for two tenants can run at once in one process, and why a
queued job can carry its tenant. The queue bootstrapper puts the tenant's
ID into the context's hidden values, which Laravel Go copies into the job's
payload.

Creating and deleting a tenant follow the same pattern
(`tenancy.Tenancy.Create` and `Delete` in `tenants.go`). The root runs the
`lifecycle` pipelines:

```
Create:  TenantCreating → repository.Insert → TenantCreated → DomainCreated…
         → set-up pipeline: create_database → migrate_database → seed_database → Config.ExtraSetUpJobs
           (in a queued SetUpTenantDatabase job with LifecycleMode = lifecycle.Queued)
Delete:  TenantDeleting → tear-down pipeline: delete_database → Config.ExtraDeleteJobs
         → delete_domains → repository.Delete → TenantDeleted
```

## Types

**Enums.** Each enum is `type X string` with exported constants, `String()`,
`Valid()`, and `ParseX(string) (X, error)`. Environment variables are parsed
through these functions, so a typo fails at startup with a clear message.

| Type | Values | Root alias |
|---|---|---|
| `identification.Strategy` | `Domain`, `Subdomain`, `DomainOrSubdomain`, `Path`, `RequestData`, `Origin` | `IdentificationStrategy` (`ByDomain`, …) |
| `bootstrapper.Kind` | `Database`, `Cache`, `Filesystem`, `Queue`, `Session`, `Redis`, `Log`, `URL` | `BootstrapperKind` |
| `database.Driver` | `SQLite`, `Postgres`, `MySQL`, `MariaDB` | `DatabaseDriver` |
| `database.PostgresMode` | `PostgresDatabase`, `PostgresSchema` | `PostgresMode` |
| `lifecycle.Step` | `CreateDatabase`, `MigrateDatabase`, `SeedDatabase`, `DeleteDatabase`, `DeleteDomains` | `LifecycleStep` |
| `lifecycle.ExecutionMode` | `Sync`, `Queued` | `ExecutionMode` |
| `tenant.Status` | `Active`, `Pending`, `Maintenance` | `TenantStatus` |

Strategies, kinds, drivers, and steps of your own are any other name. Pair
each with its implementation in the matching registry.

**Errors.** Use `errors.Is` with the sentinels and `errors.As` (or
`errors.AsType`) with the structs. Errors that should not be a 500 carry a
`StatusCode()`, so `web.Fail(err)` renders them correctly.

| Sentinel | Struct | Status |
|---|---|---|
| `tenancy.ErrTenantNotFound` | `*tenancy.NotFoundError` | 404 |
| `tenancy.ErrTenantCouldNotBeIdentified` | `*identification.Error` (strategy, identifier, cause) | the cause's: 404 for a missing tenant |
| `tenancy.ErrCentralDomainAccess` | | 404 |
| `tenancy.ErrInvalidDatabaseName` | `*database.InvalidNameError` | 422 |
| `tenancy.ErrDatabaseAlreadyExists` | `*tenancy.DatabaseExistsError` | 409 |
| `tenancy.ErrNotInitialized` | | |
| `tenancy.ErrOtherTenant` | | 404 |
| | `*tenancy.InvalidIDError` | 422 |

**Registries** are maps keyed by these enums: `identification.Registry`
(strategy → resolver), `bootstrapper.Registry` (kind → bootstrapper),
`database.Registry` (driver → manager), and `lifecycle.Registry` (step →
job). The root fills each one with the built-in implementations, then adds
yours from `Config`. Yours win when the keys match.

**Decorators** wrap an interface in the same interface.
`identification.CachedResolver` (`tenancy.CachedResolver`) caches any
resolver. `tenant.CachedRepository` (`tenancy.CachedTenantRepository`)
caches any repository's lookups.

**Embedding** shares behaviour. Embed `singledb.BelongsToTenant`
(`tenancy.BelongsToTenant`) in a model to give it a `tenant_id` that is
filled in and guarded.

## Extending

Each recipe shows two things: how an application plugs in its own
implementation, and where a built-in one goes in this repository.

### A resolver: identify tenants another way

Implement `identification.Resolver`, register it under a strategy name, and
choose that strategy:

```go
type APIKeyResolver struct{}

func (APIKeyResolver) Identifier(r *web.Request) (string, error) {
	if key := r.Header.Get("X-Api-Key"); key != "" {
		return key, nil
	}
	return "", &tenancy.NotFoundError{By: "api key"} // renders as a 404
}

func (APIKeyResolver) Resolve(ctx context.Context, key string) (*tenancy.Tenant, error) {
	id, err := db.Table("api_keys").Where("key", "=", key).Value[string](tenancy.Central(ctx), "tenant_id")
	if err != nil {
		return nil, &tenancy.NotFoundError{By: "api key"}
	}
	return tenancy.From(ctx).Find(ctx, id)
}

tenancy.Install(options, func(cfg *tenancy.Config) {
	cfg.Resolvers = map[tenancy.IdentificationStrategy]tenancy.Resolver{"api_key": APIKeyResolver{}}
	cfg.Identification = "api_key" // tenant routes now use it
})
```

For a single route group, use `identification.ByStrategy{Strategy: "api_key"}`
as middleware. When `TENANCY_RESOLVER_CACHE_TTL` is set, your resolver is
cached too.

To add a built-in strategy, add a file to `identification/` with the
resolver and its `InitializeTenancyBy…` middleware. Then add the constant to
`strategy.go`, the resolver to `DefaultResolvers` in `resolver.go`, and the
middleware to `Middleware` in `service.go`.

### A bootstrapper: make another service tenant-aware

Implement `bootstrapper.Bootstrapper`, and `bootstrapper.Reverter` if it has
something to undo. Store the tenant's value with `bootstrapper.WithValue`,
so that code can read it with `bootstrapper.Value` only while the
bootstrapper is active:

```go
const Search bootstrapper.Kind = "search"

type SearchBootstrapper struct{}

func (SearchBootstrapper) Kind() bootstrapper.Kind { return Search }

func (SearchBootstrapper) Bootstrap(ctx context.Context, t *tenant.Tenant) (context.Context, error) {
	return bootstrapper.WithValue(ctx, Search, "tenant_"+t.ID+"_"), nil
}

func IndexName(ctx context.Context, name string) string {
	prefix, _ := bootstrapper.Value[string](ctx, Search)
	return prefix + name
}

cfg.ExtraBootstrappers = append(cfg.ExtraBootstrappers, SearchBootstrapper{})
```

A bootstrapper whose `Kind()` is a built-in kind replaces the built-in one.

To add a built-in bootstrapper, add a file to `bootstrapper/`, add its kind
to `kind.go`, and add it to the registry in the root's `bootstrappers.go`.

### A database manager: support another database

Implement `database.Manager` and register it under the template
connection's URL scheme:

```go
// CockroachDB speaks PostgreSQL's protocol: reuse PostgresManager, change what differs.
type CockroachManager struct{ database.PostgresManager }

func (CockroachManager) Create(ctx context.Context, target *database.Target) error {
	conn, err := database.Server(target, "/defaultdb")
	if err != nil {
		return err
	}
	defer conn.Close()
	_, err = conn.Exec(ctx, "create database "+database.QuotePostgres(target.Name))
	return err
}

cfg.Database.Managers = map[tenancy.DatabaseDriver]tenancy.DatabaseManager{"cockroach": CockroachManager{}}
```

The template connection needs a Laravel Go driver for the scheme in
`Options.Drivers`. `target.Name` has already passed `database.CheckName`. Quote it with
`database.QuotePostgres` or `database.QuoteMySQL` before you put it in SQL.

To add a built-in manager, add a file to `database/` and a line to
`DefaultManagers` in `manager.go`. Add the driver to `driver.go` if it is a
new one.

### A lifecycle job: do more when a tenant is created or deleted

```go
type CreateCustomer struct{}

func (CreateCustomer) Step() tenancy.LifecycleStep { return "create_customer" }

func (CreateCustomer) Run(ctx context.Context, t *tenancy.Tenant) error {
	return billing.CreateCustomer(ctx, t.ID) // ctx runs centrally
}

cfg.ExtraSetUpJobs = append(cfg.ExtraSetUpJobs, CreateCustomer{})
```

Extra jobs run after the built-in steps, in both sync and queued mode. A job
whose `Step()` is a built-in step replaces that step's job. Built-in steps
live one per file in `lifecycle/`.

### A console command

In an application, write an ordinary Laravel Go command. `tenants:run` runs
any command once per tenant, inside the tenant:

```sh
go run . tenants:run reports:send --tenants=acme,globex
```

To use the tenants inside the command itself, call
`tenancy.RunForEach(ctx, ids, fn)`.

To add a built-in `tenants:*` command, add a file to `internal/commands/`.
Embed `selection` to get `--tenants`, `--skip-failing`, and `--parallel`,
and loop with `cmd.each`. Then add the command to `All` in `commands.go`.
If it needs a method of `*tenancy.Tenancy`, add that method to the
`Tenancy` interface in the same file. Command names are part of the
cross-language contract: add the same command to the Laravel Rust package.

### A feature

Implement `tenancy.Feature` (`features.Feature`): a `Register` method that
adds routes, migrations, services, and template functions to the
application. At request time, `features.TenancyOf(ctx)` returns the tenancy
service, and `features.Service[T](ctx)` returns your feature's own
configuration:

```go
type AuditLog struct{ Table string }

func (f AuditLog) Register(app *laravel.Registrar) error {
	app.Services(&f)
	app.Listeners(laravel.Listen(func(ctx context.Context, e tenancy.TenantCreated) error {
		cfg, _ := features.Service[*AuditLog](ctx)
		return db.Table(cfg.Table).Insert(ctx, db.Values{"event": "created", "tenant_id": e.Tenant.ID})
	}))
	return nil
}

cfg.Features = append(cfg.Features, AuditLog{Table: "audit_log"})
```

To add a built-in feature, create `features/<name>/` with the feature, its
tests, and a doc comment. Then add a wrapper or alias to the root's
`features.go`, if applications should reach it from `tenancy`.

### A repository, an ID generator, or a not-found page

```go
cfg.Repository = tenant.Cached(tenant.DatabaseRepository{}, time.Minute) // or your own tenant.Repository
cfg.IDGenerator = tenant.IDGeneratorFunc(func(ctx context.Context) (string, error) {
	return "t" + strconv.FormatInt(time.Now().UnixNano(), 36), nil
})
cfg.NotFound = identification.NotFoundFunc(func(r *web.Request, err error) *web.Response {
	return web.Redirect("https://example.com/signup")
})
```

## Tests

Tests live next to the code they test, as `_test.go` files in each folder.
Tests that need a running application boot one with `internal/testapp`,
which uses SQLite in a temporary directory by default. The integration tests
run only when their variables are set:

```sh
go test ./...                                                   # SQLite
TENANCY_TEST_POSTGRES_URL=postgres://… TENANCY_TEST_MYSQL_URL=mysql://… go test ./database/
TENANCY_TEST_DATABASE_URL=postgres://… go test -p 1 ./...       # the whole suite on one server
```

`-p 1` matters with a shared server, because test binaries of different
packages would otherwise create tenants on it at the same time.

## The cross-language contract

The Laravel Rust package shares the following with this one, so a Go
service and a Rust service can serve the same tenants:

- the `tenants` and `domains` schema;
- every `TENANCY_*` environment variable, with the same defaults;
- the command names;
- the event names.

Change any of them only together with the Rust package.
