package commands

import (
	"context"
	"flag"

	"go.laravel.com/console"
)

// pendingCreateCommand is tenants:pending-create.
type pendingCreateCommand struct {
	t            Tenancy
	count        int
	pendingCount int
}

func (*pendingCreateCommand) Name() string { return "tenants:pending-create" }
func (*pendingCreateCommand) Description() string {
	return "Create pending tenants until the pool holds the count"
}

func (cmd *pendingCreateCommand) Flags(flags *flag.FlagSet) {
	flags.IntVar(&cmd.count, "count", 0, "Keep this `count` of pending tenants (Config.PendingCount when omitted)")
}

func (cmd *pendingCreateCommand) Run(ctx context.Context, c *console.Console) error {
	want := cmd.count
	if want <= 0 {
		want = cmd.pendingCount
	}
	pending, err := cmd.t.Pending(ctx)
	if err != nil {
		return err
	}
	missing := want - len(pending)
	if missing <= 0 {
		c.Infof("There are already %d pending %s.", len(pending), plural(len(pending), "tenant"))
		return nil
	}
	created, err := cmd.t.CreatePending(ctx, missing)
	c.Successf("Created %d pending %s.", len(created), plural(len(created), "tenant"))

	return err
}
