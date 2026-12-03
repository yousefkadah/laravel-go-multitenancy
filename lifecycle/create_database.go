package lifecycle

import (
	"context"
	"fmt"

	"go.laravel.com/event"

	"github.com/yousefkadah/laravel-go-multitenancy/database"
	"github.com/yousefkadah/laravel-go-multitenancy/events"
	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// CreateDatabase creates the tenant's database.
func (r *Runner) CreateDatabase(ctx context.Context, t *tenant.Tenant) error {
	target, manager, err := r.Databases.Target(ctx, t)
	if err != nil {
		return err
	}
	cctx := tenant.Central(ctx)
	exists, err := manager.Exists(cctx, target)
	if err != nil {
		return fmt.Errorf("tenancy: couldn't check tenant %s's database: %w", t.ID, err)
	}
	if exists {
		return &database.AlreadyExistsError{Tenant: t.ID, Database: target.Name}
	}
	if err := event.Dispatch(cctx, events.CreatingDatabase{Tenant: t, Database: target.Name}); err != nil {
		return err
	}
	if err := manager.Create(cctx, target); err != nil {
		return fmt.Errorf("tenancy: couldn't create tenant %s's database %s: %w", t.ID, target.Name, err)
	}

	return event.Dispatch(cctx, events.DatabaseCreated{Tenant: t, Database: target.Name})
}

// CreateDatabaseJob is the job of the [CreateDatabase] step. It skips
// tenants whose data sets tenancy_create_database to false.
type CreateDatabaseJob struct{ Runner *Runner }

// Step is create_database.
func (CreateDatabaseJob) Step() Step { return CreateDatabase }

// Run creates the tenant's database.
func (j CreateDatabaseJob) Run(ctx context.Context, t *tenant.Tenant) error {
	if !t.ManagesDatabase() {
		return nil
	}

	return j.Runner.CreateDatabase(ctx, t)
}
