# Lifecycle & events

## Creating a tenant

`t.Create(ctx, tenancy.NewTenant{...})`:

1. validates the ID and domains, and refuses a database that already exists;
2. dispatches `TenantCreating`;
3. inserts the tenant and its domains in one transaction;
4. dispatches `TenantCreated`, then `DomainCreated` for each domain;
5. runs the database pipeline, each step switchable:
   - `CreatingDatabase` → create → `DatabaseCreated` (`TENANCY_CREATE_DATABASE`)
   - `MigratingDatabase` → tenant migrations → `DatabaseMigrated` (`TENANCY_MIGRATE_DATABASE`)
   - `SeedingDatabase` → tenant seeders → `DatabaseSeeded` (`TENANCY_SEED_DATABASE`)

## Deleting a tenant

`t.Delete(ctx, id)`: `TenantDeleting` → `DeletingDatabase` → drop →
`DatabaseDeleted` (`TENANCY_DELETE_DATABASE`) → delete domains and tenant →
`DomainDeleted` for each domain → `TenantDeleted`. The tenant's connection
pool is closed.

## Queued lifecycle

With `TENANCY_QUEUE_LIFECYCLE=true`, the database work moves to queued jobs:
`SetUpTenantDatabase` after creating, `DeleteTenantDatabase` after deleting.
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
