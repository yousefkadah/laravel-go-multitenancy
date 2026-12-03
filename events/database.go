package events

import "github.com/yousefkadah/laravel-go-multitenancy/tenant"

// CreatingDatabase is dispatched before a tenant's database is created.
type CreatingDatabase struct {
	Tenant   *tenant.Tenant
	Database string
}

// DatabaseCreated is dispatched after a tenant's database is created.
type DatabaseCreated struct {
	Tenant   *tenant.Tenant
	Database string
}

// MigratingDatabase is dispatched before a tenant's migrations run.
type MigratingDatabase struct {
	Tenant *tenant.Tenant
	Fresh  bool
}

// DatabaseMigrated is dispatched after a tenant's migrations ran.
type DatabaseMigrated struct {
	Tenant *tenant.Tenant
	Ran    int
	Fresh  bool
}

// SeedingDatabase is dispatched before a tenant's seeders run.
type SeedingDatabase struct{ Tenant *tenant.Tenant }

// DatabaseSeeded is dispatched after a tenant's seeders ran.
type DatabaseSeeded struct{ Tenant *tenant.Tenant }

// RollingBackDatabase is dispatched before migrations of a tenant's database
// are rolled back.
type RollingBackDatabase struct {
	Tenant *tenant.Tenant
	Steps  int
}

// DatabaseRolledBack is dispatched after migrations of a tenant's database
// are rolled back. RolledBack is how many were.
type DatabaseRolledBack struct {
	Tenant     *tenant.Tenant
	RolledBack int
}

// DeletingDatabase is dispatched before a tenant's database is deleted.
type DeletingDatabase struct {
	Tenant   *tenant.Tenant
	Database string
}

// DatabaseDeleted is dispatched after a tenant's database is deleted.
type DatabaseDeleted struct {
	Tenant   *tenant.Tenant
	Database string
}
