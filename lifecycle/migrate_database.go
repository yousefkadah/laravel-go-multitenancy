package lifecycle

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/event"

	"github.com/yousefkadah/laravel-go-multitenancy/events"
	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// Migrate runs the tenant migrations on the tenant's database, dropping
// every table first when fresh is true, and returns how many ran.
func (r *Runner) Migrate(ctx context.Context, t *tenant.Tenant, fresh bool) (int, error) {
	conn, err := r.Databases.Connection(ctx, t)
	if err != nil {
		return 0, err
	}
	cctx := tenant.Central(ctx)
	if err := event.Dispatch(cctx, events.MigratingDatabase{Tenant: t, Fresh: fresh}); err != nil {
		return 0, err
	}
	tctx, err := r.Initialize(ctx, t)
	if err != nil {
		return 0, err
	}
	migrator := db.Migrator{DB: conn, Migrations: r.Migrations}
	run := migrator.Migrate
	if fresh {
		run = migrator.Fresh
	}
	ran, err := run(tctx)
	if err != nil {
		return ran, fmt.Errorf("tenancy: couldn't migrate tenant %s: %w", t.ID, err)
	}

	return ran, event.Dispatch(cctx, events.DatabaseMigrated{Tenant: t, Ran: ran, Fresh: fresh})
}

// MigrationStatus returns the status of the tenant migrations on the
// tenant's database.
func (r *Runner) MigrationStatus(ctx context.Context, t *tenant.Tenant) ([]db.MigrationStatus, error) {
	conn, err := r.Databases.Connection(ctx, t)
	if err != nil {
		return nil, err
	}
	tctx, err := r.Initialize(ctx, t)
	if err != nil {
		return nil, err
	}

	return db.Migrator{DB: conn, Migrations: r.Migrations}.Status(tctx)
}

// MigrateDatabaseJob is the job of the [MigrateDatabase] step.
type MigrateDatabaseJob struct{ Runner *Runner }

// Step is migrate_database.
func (MigrateDatabaseJob) Step() Step { return MigrateDatabase }

// Run runs the tenant migrations.
func (j MigrateDatabaseJob) Run(ctx context.Context, t *tenant.Tenant) error {
	_, err := j.Runner.Migrate(ctx, t, false)

	return err
}
