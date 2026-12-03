# Configuration reference

## Environment variables

Shared with the Laravel Rust package: same names, same defaults.

| Variable | Default | Description |
|---|---|---|
| `TENANCY_CENTRAL_DOMAINS` | `localhost,127.0.0.1` | Comma-separated hosts of the central application. The first one gets `CentralRoutes`. |
| `TENANCY_BOOTSTRAPPERS` | `database,cache,filesystem,queue` | Bootstrappers to run: `database`, `cache`, `filesystem`, `queue`, `redis`. `session`, `log`, and `url` always run. |
| `TENANCY_DB_PREFIX` | `tenant` | Put before the tenant ID in database names. |
| `TENANCY_DB_SUFFIX` | `""` (`.sqlite` on SQLite) | Put after the tenant ID in database names. |
| `TENANCY_DB_TEMPLATE_CONNECTION` | the default connection | Connection whose URL tenant databases copy. |
| `TENANCY_POSTGRES_MODE` | `database` | `database` (one database per tenant) or `schema` (one schema per tenant). |
| `TENANCY_CACHE_PREFIX` | `tenant_%tenant%_` | Cache key prefix; `%tenant%` is the ID. |
| `TENANCY_FILESYSTEM_SUFFIX` | `tenant%tenant%` | Tenant directory on each disk. |
| `TENANCY_HEADER` | `X-Tenant` | Header read by `InitializeTenancyByRequestData`. |
| `TENANCY_QUERY_PARAMETER` | `tenant` | Query parameter read by `InitializeTenancyByRequestData`. |
| `TENANCY_PATH_PARAMETER` | `tenant` | Route parameter read by `InitializeTenancyByPath`. |
| `TENANCY_RESOLVER_CACHE_TTL` | `0` | Seconds to cache host → tenant lookups; `0` turns it off. |
| `TENANCY_CREATE_DATABASE` | `true` | Create the database when a tenant is created. |
| `TENANCY_MIGRATE_DATABASE` | `true` | Run tenant migrations after creating it. |
| `TENANCY_SEED_DATABASE` | `false` | Run tenant seeders after migrating. |
| `TENANCY_DELETE_DATABASE` | `true` | Drop the database when a tenant is deleted. |
| `TENANCY_QUEUE_LIFECYCLE` | `false` | Run the database lifecycle in queued jobs (`LifecycleMode`). |

Values with a fixed set of options (`TENANCY_BOOTSTRAPPERS`,
`TENANCY_POSTGRES_MODE`) are parsed into typed values at startup; a value
that isn't an option stops the application with a message that names it.

## `tenancy.Config`

Set these in the function you pass to `tenancy.Install`; it runs after the
environment is read, so it can change any field.

| Field | Default | |
|---|---|---|
| `TenantRoutes`, `TenantAPIRoutes` | | Tenant routes for the web and api groups. |
| `CentralRoutes` | | Central routes, on the first central domain. |
| `Identification` | `tenancy.ByDomainOrSubdomain` | Strategy for tenant routes: `ByDomain`, `BySubdomain`, `ByDomainOrSubdomain`, `ByPath`, `ByRequestData`, `ByOrigin`, or your own. |
| `Resolvers` | | Your own `tenancy.Resolver`s by strategy; one under a built-in strategy replaces it. |
| `EarlyIdentification` | `false` | Identify in the global middleware stack. |
| `TrustTenantDomains` | `true` | Replace `TrustHosts` with one that trusts tenant domains. |
| `NotFound` | 404 | `tenancy.TenantNotFoundHandler` for requests whose tenant isn't found. |
| `TenantMigrations` | | `[]db.Migration` for tenant databases. |
| `TenantRollbacks` | | Undo functions by migration name, for `tenants:rollback`. |
| `TenantSeeders` | | `[]laravel.Seeder` for tenant databases. |
| `Bootstrappers` | from `TENANCY_BOOTSTRAPPERS` | `[]tenancy.BootstrapperKind` to run. |
| `ExtraBootstrappers` | | Your own bootstrappers, run after the built-in ones; one of a built-in kind replaces it. |
| `Database.PostgresMode` | from `TENANCY_POSTGRES_MODE` | `database.PostgresDatabase` or `database.PostgresSchema`. |
| `Database.Managers` | | `tenancy.DatabaseManager`s by `tenancy.DatabaseDriver` (the URL scheme). |
| `LifecycleMode` | `lifecycle.Sync` | `lifecycle.Queued` runs the pipelines in queued jobs. |
| `ExtraSetUpJobs`, `ExtraDeleteJobs` | | Your own `tenancy.LifecycleJob`s, after the built-in steps. |
| `Repository` | `tenant.DatabaseRepository{}` | Loads and saves tenants and domains; wrap it with `tenant.Cached`. |
| `IDGenerator` | `tenant.UUIDv7{}` | IDs of tenants created without one. |
| `Drivers` | `Options.Drivers` | Database drivers tenant connections may use. |
| `MaxTenantConnections` | `100` | Tenant pools kept open. |
| `ConnectionsPerTenant` | `5` | Connections per tenant pool. |
| `PendingCount` | `5` | Pool size for `tenants:pending-create` without `--count`. |
| `Features` | | `Impersonation{}`, `TenantAssets{}`, or your own `Feature`. |

`tenancy.New(configure...)` builds the package without `Install`, for
applications that register packages themselves; then set `Config.Drivers`,
and note that `tenants:run` needs `Install`.
