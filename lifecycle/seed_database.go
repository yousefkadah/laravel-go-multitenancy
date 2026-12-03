package lifecycle

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/event"

	"github.com/yousefkadah/laravel-go-multitenancy/events"
	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// Seed runs the tenant seeders (or the ones named) on the tenant's
// database, in one transaction.
func (r *Runner) Seed(ctx context.Context, t *tenant.Tenant, names ...string) error {
	seeders := r.Seeders
	if len(names) > 0 {
		seeders = slices.DeleteFunc(slices.Clone(seeders), func(s laravel.Seeder) bool { return !slices.Contains(names, s.Name) })
		if len(seeders) == 0 {
			return fmt.Errorf("tenancy: no tenant seeder is named %s", strings.Join(names, ", "))
		}
	}
	cctx := tenant.Central(ctx)
	if err := event.Dispatch(cctx, events.SeedingDatabase{Tenant: t}); err != nil {
		return err
	}
	tctx, err := r.Initialize(ctx, t)
	if err != nil {
		return err
	}
	err = db.Transaction(tctx, func(ctx context.Context) error {
		for _, seeder := range seeders {
			run := ctx
			if seeder.WithoutEvents {
				run = event.Muted(run)
			}
			if err := seeder.Run(run); err != nil {
				return fmt.Errorf("the seeder %s: %w", cmp.Or(seeder.Name, "(unnamed)"), err)
			}
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("tenancy: couldn't seed tenant %s: %w", t.ID, err)
	}

	return event.Dispatch(cctx, events.DatabaseSeeded{Tenant: t})
}

// SeedDatabaseJob is the job of the [SeedDatabase] step.
type SeedDatabaseJob struct{ Runner *Runner }

// Step is seed_database.
func (SeedDatabaseJob) Step() Step { return SeedDatabase }

// Run runs the tenant seeders.
func (j SeedDatabaseJob) Run(ctx context.Context, t *tenant.Tenant) error {
	return j.Runner.Seed(ctx, t)
}
