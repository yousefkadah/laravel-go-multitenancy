# Bootstrappers

When a tenant is identified, `tenancy.Initialize` runs the bootstrappers and
dispatches `InitializingTenancy` and `TenancyInitialized`. Each bootstrapper
has a kind (`tenancy.BootstrapperKind`). `TENANCY_BOOTSTRAPPERS` (or
`Config.Bootstrappers`) lists the kinds to run, by default
`database,cache,filesystem,queue`, plus `redis` if you want it. The
`session`, `log`, and `url` bootstrappers always run. They run in this order:
database, cache, filesystem, queue, session, redis, log, url, then your own.
An unknown kind in `TENANCY_BOOTSTRAPPERS` stops the application at startup.

`tenancy.End` reverts them in reverse order and dispatches `EndingTenancy`
and `TenancyEnded`.

## database

Opens (or reuses) the tenant's connection pool and binds it to the context
with Laravel Go's `conn.Context(ctx)`. Every `db.From(ctx)`, `db.Table`,
model call, and `db.Transaction` that uses the context then runs on the
tenant's database.

Pools are cached by tenant: at most `MaxTenantConnections` (100) pools stay
open, least recently used first out, each with at most `ConnectionsPerTenant`
(5) connections. Deleting a tenant closes its pool.

## cache

At start-up the package wraps the store `CACHE_STORE` names in its own
`tenancy` store and makes it the default. While a tenant is active, the store
puts `TENANCY_CACHE_PREFIX` (`tenant_%tenant%_`) in front of every key, lock
included. `cache.Flush` inside a tenant forgets only that tenant's values: the
store moves the tenant to a new key generation instead of flushing the
backend. Outside a tenant it passes keys through unchanged.

Stores you open by name with `cache.Named` are not wrapped.

## filesystem

Laravel Go's disks are application-wide, so tenant files go through a
wrapper:

```go
disk := tenancy.Storage(r)            // the default disk, in the tenant's directory
disk = tenancy.Disk(r, "s3")          // a named disk
err := disk.Put(r, "logos/logo.png", data) // stored at tenant<id>/logos/logo.png
url, err := disk.URL(r, "logos/logo.png")
raw := disk.Unscoped()                // the underlying *storage.Disk
```

`TENANCY_FILESYSTEM_SUFFIX` (`tenant%tenant%`) names the directory. Paths are
cleaned, so `../` can't leave it.

## queue

Stores the tenant's ID in the context's hidden values (`tenancy_tenant`).
Laravel Go copies hidden values into every job dispatched from the context,
so the job knows its tenant. See [Queues & jobs](/automatic/queues).

## redis

Turn it on with `TENANCY_BOOTSTRAPPERS=database,cache,filesystem,queue,redis`,
then build keys with `tenancy.RedisKey(ctx, key)`, which prefixes them like
the cache.

## Sessions

Sessions are scoped by cookie domain, so domain and subdomain tenants never
share one. With path or request-data identification, tenants share a cookie
domain: `ScopeSessions` (added to `TenantRoutes`) ties each session to the
tenant that started it, and starts a fresh session when another tenant
presents it.

## Logs

Initializing adds `tenant=<id>` to the context's log attributes, so every
line logged with the context carries it.

## URLs

Inside a tenant request, Laravel Go generates URLs from the request's host, so
`urls.To` and `urls.Route` point at the tenant. In a job or a command that
runs in a tenant, `tenancy.TenantURL(ctx, "/path")` returns the URL on the
tenant's primary domain. For any tenant, use
`tenancy.From(ctx).URL(ctx, tenant, "/path")`.

## Your own bootstrappers

Implement `tenancy.Bootstrapper`: `Kind` names it, and `Bootstrap` returns
a copy of the context scoped to the tenant. `bootstrapper.WithValue` stores
a value for your kind, and `bootstrapper.Value` reads it back, but only
while your bootstrapper is active for the context's tenant:

```go
const Search bootstrapper.Kind = "search"

type SearchBootstrapper struct{}

func (SearchBootstrapper) Kind() bootstrapper.Kind { return Search }

func (SearchBootstrapper) Bootstrap(ctx context.Context, t *tenancy.Tenant) (context.Context, error) {
	return bootstrapper.WithValue(ctx, Search, "tenant_"+t.ID+"_"), nil
}

func IndexName(ctx context.Context, name string) string {
	prefix, _ := bootstrapper.Value[string](ctx, Search) // "" outside a tenant
	return prefix + name
}

tenancy.Install(options, func(cfg *tenancy.Config) {
	cfg.ExtraBootstrappers = append(cfg.ExtraBootstrappers, SearchBootstrapper{})
})
```

Implement `Revert(ctx context.Context) context.Context` too
(`tenancy.Reverter`) if the bootstrapper has something to undo when tenancy
ends. A bootstrapper whose kind is a built-in kind, such as
`bootstrapper.Cache`, replaces the built-in one.
