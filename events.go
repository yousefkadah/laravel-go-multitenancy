package tenancy

// The package dispatches these events with Laravel's event dispatcher. Listen
// for them as for any event:
//
//	laravel.Listen(func(ctx context.Context, e tenancy.TenantCreated) error {
//		return mail.Send(ctx, mails.Welcome{Tenant: e.Tenant})
//	})
//
// A listener of an -ing event (such as TenantCreating) that returns an error
// stops what's about to happen. The event names are shared with the Laravel
// Rust package.

// TenantCreating is dispatched before a tenant is inserted.
type TenantCreating struct{ Tenant *Tenant }

// TenantCreated is dispatched after a tenant and its domains are inserted,
// before its database is set up.
type TenantCreated struct{ Tenant *Tenant }

// TenantUpdated is dispatched after a tenant's data is saved.
type TenantUpdated struct{ Tenant *Tenant }

// TenantDeleting is dispatched before a tenant is deleted.
type TenantDeleting struct{ Tenant *Tenant }

// TenantDeleted is dispatched after a tenant, its domains, and its database
// are deleted.
type TenantDeleted struct{ Tenant *Tenant }

// DomainCreated is dispatched after a domain is added to a tenant.
type DomainCreated struct {
	Tenant *Tenant
	Domain Domain
}

// DomainDeleted is dispatched after a domain is removed from a tenant.
type DomainDeleted struct {
	Tenant *Tenant
	Domain Domain
}

// CreatingDatabase is dispatched before a tenant's database is created.
type CreatingDatabase struct {
	Tenant   *Tenant
	Database string
}

// DatabaseCreated is dispatched after a tenant's database is created.
type DatabaseCreated struct {
	Tenant   *Tenant
	Database string
}

// MigratingDatabase is dispatched before a tenant's migrations run.
type MigratingDatabase struct {
	Tenant *Tenant
	Fresh  bool
}

// DatabaseMigrated is dispatched after a tenant's migrations ran.
type DatabaseMigrated struct {
	Tenant *Tenant
	Ran    int
	Fresh  bool
}

// SeedingDatabase is dispatched before a tenant's seeders run.
type SeedingDatabase struct{ Tenant *Tenant }

// DatabaseSeeded is dispatched after a tenant's seeders ran.
type DatabaseSeeded struct{ Tenant *Tenant }

// RollingBackDatabase is dispatched before migrations of a tenant's database
// are rolled back.
type RollingBackDatabase struct {
	Tenant *Tenant
	Steps  int
}

// DatabaseRolledBack is dispatched after migrations of a tenant's database
// are rolled back. RolledBack is how many were.
type DatabaseRolledBack struct {
	Tenant     *Tenant
	RolledBack int
}

// DeletingDatabase is dispatched before a tenant's database is deleted.
type DeletingDatabase struct {
	Tenant   *Tenant
	Database string
}

// DatabaseDeleted is dispatched after a tenant's database is deleted.
type DatabaseDeleted struct {
	Tenant   *Tenant
	Database string
}

// InitializingTenancy is dispatched before a context starts running in a
// tenant.
type InitializingTenancy struct{ Tenant *Tenant }

// TenancyInitialized is dispatched after a context starts running in a
// tenant, with that context.
type TenancyInitialized struct{ Tenant *Tenant }

// EndingTenancy is dispatched before a context stops running in a tenant.
type EndingTenancy struct{ Tenant *Tenant }

// TenancyEnded is dispatched after a context stops running in a tenant.
type TenancyEnded struct{ Tenant *Tenant }

// TenantMaintenanceModeEnabled is dispatched after tenants:down.
type TenantMaintenanceModeEnabled struct{ Tenant *Tenant }

// TenantMaintenanceModeDisabled is dispatched after tenants:up.
type TenantMaintenanceModeDisabled struct{ Tenant *Tenant }

// PendingTenantCreated is dispatched after a pending tenant is created.
type PendingTenantCreated struct{ Tenant *Tenant }

// PendingTenantPulled is dispatched after a pending tenant is claimed.
type PendingTenantPulled struct{ Tenant *Tenant }
