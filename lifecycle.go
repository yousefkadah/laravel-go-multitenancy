package tenancy

import (
	"context"

	"go.laravel.com/db"

	"github.com/yousefkadah/laravel-go-multitenancy/bootstrapper"
	"github.com/yousefkadah/laravel-go-multitenancy/lifecycle"
	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// The lifecycle of the lifecycle folder.
type (
	// LifecycleStep names a step of a lifecycle pipeline, such as
	// migrate_database.
	LifecycleStep = lifecycle.Step
	// LifecycleJob is one step of a lifecycle pipeline. See [lifecycle.Job].
	LifecycleJob = lifecycle.Job
	// ExecutionMode is when lifecycle pipelines run: sync or queued.
	ExecutionMode = lifecycle.ExecutionMode
	// SetUpTenantDatabase is the queued set-up job. See
	// [lifecycle.SetUpTenantDatabase].
	SetUpTenantDatabase = lifecycle.SetUpTenantDatabase
	// DeleteTenantDatabase is the queued tear-down job. See
	// [lifecycle.DeleteTenantDatabase].
	DeleteTenantDatabase = lifecycle.DeleteTenantDatabase
)

// newLifecycle builds the lifecycle service for cfg.
func (t *Tenancy) newLifecycle(cfg Config) *lifecycle.Service {
	runner := &lifecycle.Runner{
		Databases:  t.dbs,
		Tenants:    cfg.Repository,
		Initialize: t.Initialize,
		Migrations: cfg.TenantMigrations,
		Rollbacks:  cfg.TenantRollbacks,
		Seeders:    cfg.TenantSeeders,
	}
	var setUp, tearDown []lifecycle.Step
	if cfg.enabled(bootstrapper.Database) {
		if cfg.CreateDatabase {
			setUp = append(setUp, lifecycle.CreateDatabase)
		}
		if cfg.MigrateDatabase {
			setUp = append(setUp, lifecycle.MigrateDatabase)
		}
		if cfg.SeedDatabase {
			setUp = append(setUp, lifecycle.SeedDatabase)
		}
		if cfg.DeleteDatabase {
			tearDown = append(tearDown, lifecycle.DeleteDatabase)
		}
	}
	jobs := runner.Jobs()

	return &lifecycle.Service{
		Runner:   runner,
		SetUp:    jobs.Build(setUp, cfg.ExtraSetUpJobs),
		TearDown: jobs.Build(tearDown, cfg.ExtraDeleteJobs),
		Mode:     cfg.LifecycleMode,
	}
}

// lifecycle returns the lifecycle service.
func (t *Tenancy) lifecycle() *lifecycle.Service {
	t.mu.RLock()
	defer t.mu.RUnlock()

	return t.lc
}

// SetUpDatabase runs the set-up pipeline of a tenant: create its database,
// migrate it, and seed it, each as Config says, then Config.ExtraSetUpJobs.
func (t *Tenancy) SetUpDatabase(ctx context.Context, tn *Tenant) error {
	return t.lifecycle().SetUp.Run(tenant.Central(ctx), tn)
}

// CreateDatabase creates the tenant's database. It refuses a database that
// already exists with a *DatabaseExistsError.
func (t *Tenancy) CreateDatabase(ctx context.Context, tn *Tenant) error {
	return t.lifecycle().Runner.CreateDatabase(ctx, tn)
}

// DeleteDatabase deletes the tenant's database and closes its connections.
func (t *Tenancy) DeleteDatabase(ctx context.Context, tn *Tenant) error {
	return t.lifecycle().Runner.DeleteDatabase(ctx, tn)
}

// DatabaseExists reports whether the tenant's database exists.
func (t *Tenancy) DatabaseExists(ctx context.Context, tn *Tenant) (bool, error) {
	return t.lifecycle().Runner.DatabaseExists(ctx, tn)
}

// Migrate runs Config.TenantMigrations on the tenant's database, dropping
// every table first when fresh is true, and returns how many ran.
func (t *Tenancy) Migrate(ctx context.Context, tn *Tenant, fresh bool) (int, error) {
	return t.lifecycle().Runner.Migrate(ctx, tn, fresh)
}

// Rollback undoes the last steps batches of tenant migrations on the
// tenant's database, newest first, with the functions in
// Config.TenantRollbacks, and returns how many it undid. It undoes nothing
// when a migration in those batches has no rollback function.
func (t *Tenancy) Rollback(ctx context.Context, tn *Tenant, steps int) (int, error) {
	return t.lifecycle().Runner.Rollback(ctx, tn, steps)
}

// MigrationStatus returns the status of Config.TenantMigrations on the
// tenant's database.
func (t *Tenancy) MigrationStatus(ctx context.Context, tn *Tenant) ([]db.MigrationStatus, error) {
	return t.lifecycle().Runner.MigrationStatus(ctx, tn)
}

// Seed runs Config.TenantSeeders (or the ones named) on the tenant's
// database, in one transaction.
func (t *Tenancy) Seed(ctx context.Context, tn *Tenant, names ...string) error {
	return t.lifecycle().Runner.Seed(ctx, tn, names...)
}
