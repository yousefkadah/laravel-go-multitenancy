# Lifecycle & events

## Creating a tenant

`t.Create(ctx, tenancy.NewTenant{...})`:

1. validates the ID and domains, and refuses a database that already exists;
2. dispatches `TenantCreating`;
3. inserts the tenant and its domains in one transaction (through
   `Config.Repository`);
4. dispatches `TenantCreated`, then `DomainCreated` for each domain;
5. runs the set-up pipeline. Each step (`tenancy.LifecycleStep`) can be
   switched off:
   - `create_database`: `CreatingDatabase` → create → `DatabaseCreated` (`TENANCY_CREATE_DATABASE`)
   - `migrate_database`: `MigratingDatabase` → tenant migrations → `DatabaseMigrated` (`TENANCY_MIGRATE_DATABASE`)
   - `seed_database`: `SeedingDatabase` → tenant seeders → `DatabaseSeeded` (`TENANCY_SEED_DATABASE`)
   - then `Config.ExtraSetUpJobs`, in order.

A failing step stops the pipeline, and the error names the step.

## Deleting a tenant

`t.Delete(ctx, id)`: `TenantDeleting` → the tear-down pipeline
(`delete_database`: `DeletingDatabase` → drop → `DatabaseDeleted`
(`TENANCY_DELETE_DATABASE`), then `Config.ExtraDeleteJobs`) → the tenant's
connection pool is closed → `delete_domains`: `DomainDeleted` for each
domain → the tenant row is deleted → `TenantDeleted`.

## Your own steps

A step is a `tenancy.LifecycleJob`:

```go
type CreateCustomer struct{}

func (CreateCustomer) Step() tenancy.LifecycleStep { return "create_customer" }

func (CreateCustomer) Run(ctx context.Context, t *tenancy.Tenant) error {
	return billing.CreateCustomer(ctx, t.ID) // ctx runs centrally
}

tenancy.Install(options, func(cfg *tenancy.Config) {
	cfg.ExtraSetUpJobs = append(cfg.ExtraSetUpJobs, CreateCustomer{})
})
```

A job whose step is a built-in step, such as `lifecycle.MigrateDatabase`,
replaces that step's job.

## Queued lifecycle

With `TENANCY_QUEUE_LIFECYCLE=true` (`Config.LifecycleMode =
lifecycle.Queued`), the pipelines move to queued jobs: `SetUpTenantDatabase`
after creating, `DeleteTenantDatabase` after deleting. Your own jobs run in
them too.
The request that creates a tenant returns at once; listen for
`DatabaseMigrated` to know when the tenant is ready.

## All events

| Event | Fields |
|---|---|
| `TenantCreating`, `TenantCreated`, `TenantUpdated`, `TenantDeleting`, `TenantDeleted` | `Tenant` |
| `DomainCreated`, `DomainDeleted` | `Tenant`, `Domain` |
| `CreatingDatabase`, `DatabaseCreated`, `DeletingDatabase`, `DatabaseDeleted` | `Tenant`, `Database` |
| `MigratingDatabase` | `Tenant`, `Fresh` |
| `DatabaseMigrated` | `Tenant`, `Ran`, `Fresh` |
| `SeedingDatabase`, `DatabaseSeeded` | `Tenant` |
| `RollingBackDatabase` | `Tenant`, `Steps` |
| `DatabaseRolledBack` | `Tenant`, `RolledBack` |
| `InitializingTenancy`, `TenancyInitialized`, `EndingTenancy`, `TenancyEnded` | `Tenant` |
| `TenantMaintenanceModeEnabled`, `TenantMaintenanceModeDisabled` | `Tenant` |
| `PendingTenantCreated`, `PendingTenantPulled` | `Tenant` |

The names match the Laravel Rust package's. Listen like any Laravel Go event:

```go
laravel.Options{
	Listeners: []laravel.Listener{
		laravel.Listen(func(ctx context.Context, e tenancy.DatabaseMigrated) error {
			slog.InfoContext(ctx, "tenant ready", "tenant", e.Tenant.ID, "migrations", e.Ran)
			return nil
		}),
	},
}
```

Returning an error from a `TenantCreating` or `TenantDeleting` listener stops
the operation (when it isn't dispatched inside your own transaction, where
Laravel Go defers `Listen` listeners until commit; use
`laravel.ListenAtDispatch` to run them at once).
