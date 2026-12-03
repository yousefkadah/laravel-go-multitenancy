package lifecycle

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/event"

	"github.com/yousefkadah/laravel-go-multitenancy/events"
	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// Rollback undoes the last steps batches of tenant migrations on the
// tenant's database, newest first, with the functions in
// the rollbacks, and returns how many it undid. It undoes nothing
// when a migration in those batches has no rollback function.
func (r *Runner) Rollback(ctx context.Context, t *tenant.Tenant, steps int) (int, error) {
	steps = max(steps, 1)
	conn, err := r.Databases.Connection(ctx, t)
	if err != nil {
		return 0, err
	}
	cctx := tenant.Central(ctx)
	tctx, err := r.Initialize(ctx, t)
	if err != nil {
		return 0, err
	}
	type record struct {
		ID        int64
		Migration string
		Batch     int
	}
	exists, err := conn.Schema().HasTable(tctx, "migrations")
	if err != nil || !exists {
		return 0, err
	}
	records, err := db.Table("migrations").On(conn).OrderByDesc("batch").OrderByDesc("id").Get[record](tctx)
	if err != nil {
		return 0, err
	}
	var undo []record
	batches := 0
	for i, r := range records {
		if i == 0 || r.Batch != records[i-1].Batch {
			batches++
		}
		if batches > steps {
			break
		}
		undo = append(undo, r)
	}
	rollbacks := r.Rollbacks
	for _, r := range undo {
		if rollbacks[r.Migration] == nil {
			return 0, fmt.Errorf("tenancy: the tenant migration %s has no rollback: add it to the rollbacks, or use tenants:migrate-fresh", r.Migration)
		}
	}
	if err := event.Dispatch(cctx, events.RollingBackDatabase{Tenant: t, Steps: steps}); err != nil {
		return 0, err
	}
	done := 0
	for _, r := range undo {
		err := db.Transaction(tctx, func(ctx context.Context) error {
			if err := rollbacks[r.Migration](ctx); err != nil {
				return err
			}
			_, err := db.Table("migrations").WhereEq("id", r.ID).Delete(ctx)

			return err
		})
		if err != nil {
			return done, fmt.Errorf("tenancy: couldn't roll back %s for tenant %s: %w", r.Migration, t.ID, err)
		}
		done++
	}

	return done, event.Dispatch(cctx, events.DatabaseRolledBack{Tenant: t, RolledBack: done})
}
