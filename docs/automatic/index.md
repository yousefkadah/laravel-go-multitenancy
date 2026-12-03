# What's automatic

The package's first rule: you shouldn't have to think about tenant scope.
Inside a tenant route, or any code that runs with a tenant's context, this is
what happens without you writing anything, and where you need one line.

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
| Sessions | ✅ | per domain by cookie; `ScopeSessions` on tenant routes |
| Console commands | ✅ | `tenants:run <any command>` runs it once per tenant |
| URL generation inside a tenant request | ✅ | Laravel Go roots URLs at the request's host |
| URL generation in jobs and commands | ⚠️ | `tenancy.From(ctx).URL(ctx, tenant, path)` |
| Files | ⚠️ | `tenancy.Storage(ctx)` instead of `storage.From(ctx)` |
| Redis keys | ⚠️ | `tenancy.RedisKey(ctx, key)` |
| Per-tenant config values | ⚠️ | `tenancy.Setting(ctx, key, fallback)` |
| Single-database: filling `tenant_id`, guarding writes | ✅ | embed `tenancy.BelongsToTenant` |
| Single-database: filtering reads | ⚠️ | `tenancy.Query[M](ctx)`: Laravel Go has no global scopes |
| Tenant migrations on create | ✅ | lifecycle pipeline |
| Rolling back tenant migrations | ⚠️ | migrations are forward-only: add `Config.TenantRollbacks` |
| Broadcasting channel and search index prefixes | ❌ | on the roadmap |

## Why some rows need a step

Laravel Go keeps the database connection on the context, and the package can
put the tenant's connection there. It builds disks, named cache stores, the
config, and the URL generator once for the whole application, and offers no
hook to swap them per request. So the package:

- wraps the **default** cache store when the application starts (it becomes
  the `tenancy` store, which prefixes keys while a tenant is active);
- carries the tenant ID in the context's **hidden values**, which Laravel Go
  copies into every queued job;
- binds the tenant's **connection** to the context;
- and gives you a one-line helper for the rest.

## Escape hatches

```go
ctx = tenancy.Central(ctx)                         // central database, tenant still known
err = tenancy.RunCentral(ctx, func(ctx context.Context) error { ... })
ctx, err = tenancy.Initialize(ctx, tenant)         // become a tenant
err = tenancy.Run(ctx, tenant, fn)                 // run fn as tenant
err = tenancy.RunFor(ctx, "acme", fn)
err = tenancy.RunForEach(ctx, nil, func(ctx context.Context, t *tenancy.Tenant) error { ... })
ctx = tenancy.End(ctx)                             // back to central
```
