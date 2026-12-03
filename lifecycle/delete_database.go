package lifecycle

import (
	"context"
	"fmt"

	"go.laravel.com/event"

	"github.com/yousefkadah/laravel-go-multitenancy/events"
	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// DeleteDatabase deletes the tenant's database and closes its connections.
func (r *Runner) DeleteDatabase(ctx context.Context, t *tenant.Tenant) error {
	target, manager, err := r.Databases.Target(ctx, t)
	if err != nil {
		return err
	}
	cctx := tenant.Central(ctx)
	if err := event.Dispatch(cctx, events.DeletingDatabase{Tenant: t, Database: target.Name}); err != nil {
		return err
	}
	r.Databases.Forget(t.ID)
	if err := manager.Delete(cctx, target); err != nil {
		return fmt.Errorf("tenancy: couldn't delete tenant %s's database %s: %w", t.ID, target.Name, err)
	}

	return event.Dispatch(cctx, events.DatabaseDeleted{Tenant: t, Database: target.Name})
}

// DeleteDatabaseJob is the job of the [DeleteDatabase] step. It skips
// tenants whose data sets tenancy_create_database to false.
type DeleteDatabaseJob struct{ Runner *Runner }

// Step is delete_database.
func (DeleteDatabaseJob) Step() Step { return DeleteDatabase }

// Run deletes the tenant's database.
func (j DeleteDatabaseJob) Run(ctx context.Context, t *tenant.Tenant) error {
	if !t.ManagesDatabase() {
		return nil
	}

	return j.Runner.DeleteDatabase(ctx, t)
}
