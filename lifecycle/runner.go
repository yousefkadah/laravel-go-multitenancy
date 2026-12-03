package lifecycle

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/db"

	"github.com/yousefkadah/laravel-go-multitenancy/database"
	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// Runner does the work of the built-in steps. The tenancy package builds it
// from tenancy.Config.
type Runner struct {
	// Databases are the tenant databases.
	Databases *database.Databases
	// Tenants loads and saves tenants.
	Tenants tenant.Repository
	// Initialize runs a context in a tenant: tenancy.Initialize.
	Initialize func(ctx context.Context, t *tenant.Tenant) (context.Context, error)
	// Migrations are the tenant migrations.
	Migrations []db.Migration
	// Rollbacks undo tenant migrations, by name.
	Rollbacks map[string]func(ctx context.Context) error
	// Seeders are the tenant seeders.
	Seeders []laravel.Seeder
}

// Jobs returns the built-in job of each step.
func (r *Runner) Jobs() Registry {
	return Registry{
		CreateDatabase:  CreateDatabaseJob{Runner: r},
		MigrateDatabase: MigrateDatabaseJob{Runner: r},
		SeedDatabase:    SeedDatabaseJob{Runner: r},
		DeleteDatabase:  DeleteDatabaseJob{Runner: r},
		DeleteDomains:   DeleteDomainsJob{Runner: r},
	}
}

// DatabaseExists reports whether t's database exists.
func (r *Runner) DatabaseExists(ctx context.Context, t *tenant.Tenant) (bool, error) {
	return r.Databases.Exists(ctx, t)
}

// RefuseExisting returns a *database.AlreadyExistsError when t's database
// already exists, so a new tenant is never handed a database it didn't
// create.
func (r *Runner) RefuseExisting(ctx context.Context, t *tenant.Tenant) error {
	target, manager, err := r.Databases.Target(ctx, t)
	if err != nil {
		return err
	}
	exists, err := manager.Exists(tenant.Central(ctx), target)
	if err != nil {
		return err
	}
	if exists {
		return &database.AlreadyExistsError{Tenant: t.ID, Database: target.Name}
	}

	return nil
}

// EnsureDatabase creates t's database when it's missing, such as for a
// tenant created with TENANCY_CREATE_DATABASE off.
func (r *Runner) EnsureDatabase(ctx context.Context, t *tenant.Tenant) error {
	if !t.ManagesDatabase() {
		return nil
	}
	if exists, err := r.DatabaseExists(ctx, t); err != nil || exists {
		return err
	}

	return r.CreateDatabase(ctx, t)
}
