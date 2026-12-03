package commands

import (
	"context"
	"flag"

	"go.laravel.com/console"

	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// seedCommand is tenants:seed.
type seedCommand struct {
	t       Tenancy
	classes string
	selection
}

func (*seedCommand) Name() string        { return "tenants:seed" }
func (*seedCommand) Description() string { return "Run the tenant seeders on tenant databases" }

func (cmd *seedCommand) Flags(flags *flag.FlagSet) {
	cmd.register(flags)
	flags.StringVar(&cmd.classes, "class", "", "Run only the tenant seeders with these comma separated `names`")
}

func (cmd *seedCommand) Run(ctx context.Context, c *console.Console) error {
	return cmd.each(ctx, cmd.t, c, func(ctx context.Context, tn *tenant.Tenant) (string, error) {
		if err := cmd.t.Seed(ctx, tn, ids(cmd.classes)...); err != nil {
			return "", err
		}

		return "seeded", nil
	})
}
