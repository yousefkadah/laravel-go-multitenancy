package commands

import (
	"context"
	"flag"

	"go.laravel.com/console"

	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// upCommand is tenants:up.
type upCommand struct {
	t Tenancy
	selection
}

func (*upCommand) Name() string        { return "tenants:up" }
func (*upCommand) Description() string { return "Take tenants out of maintenance mode" }

func (cmd *upCommand) Flags(flags *flag.FlagSet) { cmd.register(flags) }

func (cmd *upCommand) Run(ctx context.Context, c *console.Console) error {
	return cmd.each(ctx, cmd.t, c, func(ctx context.Context, tn *tenant.Tenant) (string, error) {
		return "live", cmd.t.Up(ctx, tn)
	})
}
