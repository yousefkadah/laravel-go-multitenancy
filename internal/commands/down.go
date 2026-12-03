package commands

import (
	"context"
	"flag"

	"go.laravel.com/console"

	"github.com/yousefkadah/laravel-go-multitenancy/features/maintenance"
	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// downCommand is tenants:down.
type downCommand struct {
	t       Tenancy
	message string
	retry   int
	secret  string
	allow   string
	selection
}

func (*downCommand) Name() string        { return "tenants:down" }
func (*downCommand) Description() string { return "Put tenants in maintenance mode" }

func (cmd *downCommand) Flags(flags *flag.FlagSet) {
	cmd.register(flags)
	flags.StringVar(&cmd.message, "message", "", "Show this `text` on the 503 page")
	flags.IntVar(&cmd.retry, "retry", 0, "Send this Retry-After `seconds` value")
	flags.StringVar(&cmd.secret, "secret", "", "Let requests with this `secret` in the X-Tenancy-Bypass header through")
	flags.StringVar(&cmd.allow, "allow", "", "Let requests from these comma separated `ips` through")
}

func (cmd *downCommand) Run(ctx context.Context, c *console.Console) error {
	mode := maintenance.Mode{Message: cmd.message, Retry: cmd.retry, Secret: cmd.secret, Allowed: ids(cmd.allow)}

	return cmd.each(ctx, cmd.t, c, func(ctx context.Context, tn *tenant.Tenant) (string, error) {
		return "in maintenance mode", cmd.t.Down(ctx, tn, mode)
	})
}
