package commands

import (
	"context"
	"flag"
	"fmt"

	"go.laravel.com/console"

	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// rollbackCommand is tenants:rollback.
type rollbackCommand struct {
	t     Tenancy
	steps int
	selection
}

func (*rollbackCommand) Name() string { return "tenants:rollback" }
func (*rollbackCommand) Description() string {
	return "Roll back the last batch of tenant migrations on tenant databases"
}

func (cmd *rollbackCommand) Flags(flags *flag.FlagSet) {
	cmd.register(flags)
	flags.IntVar(&cmd.steps, "step", 1, "Roll back this `count` of batches")
}

func (cmd *rollbackCommand) Run(ctx context.Context, c *console.Console) error {
	return cmd.each(ctx, cmd.t, c, func(ctx context.Context, tn *tenant.Tenant) (string, error) {
		undone, err := cmd.t.Rollback(ctx, tn, cmd.steps)
		if err != nil {
			return "", err
		}

		return fmt.Sprintf("rolled back %d %s", undone, plural(undone, "migration")), nil
	})
}
