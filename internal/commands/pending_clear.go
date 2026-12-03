package commands

import (
	"context"
	"flag"
	"time"

	"go.laravel.com/console"
)

// pendingClearCommand is tenants:pending-clear.
type pendingClearCommand struct {
	t         Tenancy
	olderThan time.Duration
}

func (*pendingClearCommand) Name() string { return "tenants:pending-clear" }
func (*pendingClearCommand) Description() string {
	return "Delete pending tenants and their databases"
}

func (cmd *pendingClearCommand) Flags(flags *flag.FlagSet) {
	flags.DurationVar(&cmd.olderThan, "older-than", 0, "Delete only pending tenants created more than this `duration` ago, such as 72h")
}

func (cmd *pendingClearCommand) Run(ctx context.Context, c *console.Console) error {
	deleted, err := cmd.t.ClearPending(ctx, cmd.olderThan)
	c.Successf("Deleted %d pending %s.", deleted, plural(deleted, "tenant"))

	return err
}
