package database

import (
	"context"
	"maps"

	"go.laravel.com/db"

	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// Target describes one tenant's database for a [Manager].
type Target struct {
	// Tenant is the tenant whose database this is.
	Tenant *tenant.Tenant
	// Name is the tenant database's name, such as tenantacme. On SQLite, it
	// is the file name, such as tenantacme.sqlite.
	Name string
	// Driver is the driver of the template connection.
	Driver Driver
	// Template is the connection the tenant's database copies.
	Template db.Config
	// Config is the tenant database's connection. Configure fills it.
	Config db.Config
	// Central is the central database.
	Central *db.DB
	// Drivers are the drivers that may open the database.
	Drivers []db.Driver
	// BasePath is the application's base path, for relative SQLite paths.
	BasePath string
}

// Manager creates, deletes, and connects to tenant databases of one
// [Driver]. It's the DatabaseManager of the Laravel Rust package. Replace
// or add managers with tenancy.Config.Database.Managers.
type Manager interface {
	// Configure fills target.Config from target.Template and target.Name.
	Configure(target *Target) error
	// Create creates the database.
	Create(ctx context.Context, target *Target) error
	// Delete deletes the database and everything in it.
	Delete(ctx context.Context, target *Target) error
	// Exists reports whether the database exists.
	Exists(ctx context.Context, target *Target) (bool, error)
}

// Suffixer is a [Manager] whose database names get a suffix when
// TENANCY_DB_SUFFIX isn't set, such as .sqlite for SQLite files.
type Suffixer interface {
	DefaultSuffix() string
}

// Registry maps drivers to their managers.
type Registry map[Driver]Manager

// DefaultManagers returns the built-in managers, with PostgreSQL in mode.
func DefaultManagers(mode PostgresMode) Registry {
	var postgres Manager = PostgresManager{}
	if mode == PostgresSchema {
		postgres = PostgresSchemaManager{}
	}

	return Registry{
		SQLite:   SQLiteManager{},
		Postgres: postgres,
		MySQL:    MySQLManager{},
		MariaDB:  MySQLManager{},
	}
}

// With returns a copy of r with managers added or replaced.
func (r Registry) With(managers map[Driver]Manager) Registry {
	out := maps.Clone(r)
	for driver, manager := range managers {
		out[normalize(string(driver))] = manager
	}

	return out
}
