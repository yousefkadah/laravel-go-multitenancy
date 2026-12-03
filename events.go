package tenancy

import "github.com/yousefkadah/laravel-go-multitenancy/events"

// The events of the events folder, so listeners import one path. Each is
// the same type as its events.X original.
type (
	TenantCreating                = events.TenantCreating
	TenantCreated                 = events.TenantCreated
	TenantUpdated                 = events.TenantUpdated
	TenantDeleting                = events.TenantDeleting
	TenantDeleted                 = events.TenantDeleted
	DomainCreated                 = events.DomainCreated
	DomainDeleted                 = events.DomainDeleted
	CreatingDatabase              = events.CreatingDatabase
	DatabaseCreated               = events.DatabaseCreated
	MigratingDatabase             = events.MigratingDatabase
	DatabaseMigrated              = events.DatabaseMigrated
	SeedingDatabase               = events.SeedingDatabase
	DatabaseSeeded                = events.DatabaseSeeded
	RollingBackDatabase           = events.RollingBackDatabase
	DatabaseRolledBack            = events.DatabaseRolledBack
	DeletingDatabase              = events.DeletingDatabase
	DatabaseDeleted               = events.DatabaseDeleted
	InitializingTenancy           = events.InitializingTenancy
	TenancyInitialized            = events.TenancyInitialized
	EndingTenancy                 = events.EndingTenancy
	TenancyEnded                  = events.TenancyEnded
	TenantMaintenanceModeEnabled  = events.TenantMaintenanceModeEnabled
	TenantMaintenanceModeDisabled = events.TenantMaintenanceModeDisabled
	PendingTenantCreated          = events.PendingTenantCreated
	PendingTenantPulled           = events.PendingTenantPulled
)
