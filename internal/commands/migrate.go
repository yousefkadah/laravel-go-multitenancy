package commands

import (
	"cmp"
	"context"
	"flag"
	"fmt"

	"go.laravel.com/console"

	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// migrateCommand is tenants:migrate and tenants:migrate-fresh.
type migrateCommand struct {
	t     Tenancy
	name  string
	fresh bool
	seed  bool
	selection
}

func (cmd *migrateCommand) Name() string { return cmp.Or(cmd.name, "tenants:migrate") }

func (cmd *migrateCommand) Description() string {
	if cmd.name != "" {
		return "Drop every table of tenant databases and run the tenant migrations"
	}

	return "Run the tenant migrations on tenant databases"
}

func (cmd *migrateCommand) Flags(flags *flag.FlagSet) {
	cmd.register(flags)
	if cmd.name == "" {
		flags.BoolVar(&cmd.fresh, "fresh", false, "Drop every table first")
	}
	flags.BoolVar(&cmd.seed, "seed", false, "Run the tenant seeders after migrating")
}

func (cmd *migrateCommand) Run(ctx context.Context, c *console.Console) error {
	return cmd.each(ctx, cmd.t, c, func(ctx context.Context, tn *tenant.Tenant) (string, error) {
		if !cmd.fresh {
			if err := cmd.t.EnsureDatabase(ctx, tn); err != nil {
				return "", err
			}
		}
		ran, err := cmd.t.Migrate(ctx, tn, cmd.fresh)
		if err != nil {
			return "", err
		}
		message := fmt.Sprintf("ran %d %s", ran, plural(ran, "migration"))
		if cmd.seed {
			if err := cmd.t.Seed(ctx, tn); err != nil {
				return "", err
			}
			message += " and seeded"
		}

		return message, nil
	})
}
