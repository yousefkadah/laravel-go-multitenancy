package commands

import (
	"context"
	"flag"
	"slices"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// runCommand is tenants:run.
type runCommand struct {
	t   Tenancy
	app func() (*laravel.App, bool)
	selection
}

func (*runCommand) Name() string { return "tenants:run" }
func (*runCommand) Description() string {
	return "Run a console command once for each tenant, inside the tenant"
}

func (*runCommand) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "COMMAND", Description: "The command and its arguments and flags, such as users:prune --days=30", Required: true, Many: true}}
}

func (cmd *runCommand) Flags(flags *flag.FlagSet) { cmd.register(flags) }

func (cmd *runCommand) Run(ctx context.Context, c *console.Console) error {
	app, ok := cmd.app()
	if !ok {
		return ErrNoApp
	}
	if strings.HasPrefix(c.Args[0], "tenants:run") {
		return console.Usagef("tenants:run can't run itself")
	}
	if cmd.parallel > 1 {
		return console.Usagef("tenants:run runs commands one tenant at a time: drop --parallel")
	}
	args := slices.Clone(c.Args)

	return cmd.each(ctx, cmd.t, c, func(ctx context.Context, tn *tenant.Tenant) (string, error) {
		c.Infof("Running %s for tenant %s.", args[0], tn.ID)
		tctx, err := cmd.t.Initialize(ctx, tn)
		if err != nil {
			return "", err
		}
		defer cmd.t.End(tctx)
		if err := app.Call(tctx, c, args...); err != nil {
			return "", err
		}

		return "done", nil
	})
}
