package commands

import (
	"context"
	"flag"
	"fmt"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"
)

// deleteCommand is tenants:delete.
type deleteCommand struct {
	t     Tenancy
	force bool
}

func (*deleteCommand) Name() string { return "tenants:delete" }
func (*deleteCommand) Description() string {
	return "Delete tenants, their domains, and their databases"
}

func (*deleteCommand) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "ID", Description: "The IDs of the tenants to delete", Required: true, Many: true}}
}

func (cmd *deleteCommand) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&cmd.force, "force", false, "Delete without asking")
}

func (cmd *deleteCommand) Run(ctx context.Context, c *console.Console) error {
	if !cmd.force {
		ok, err := c.Confirm(ctx, fmt.Sprintf("Delete %s and every database the package created for them?", strings.Join(c.Args, ", ")), false)
		if err != nil {
			return err
		}
		if !ok {
			c.Info("Nothing was deleted. Pass --force to delete without asking.")
			return nil
		}
	}
	for _, id := range c.Args {
		if err := cmd.t.Delete(ctx, id); err != nil {
			return err
		}
		c.Successf("Deleted tenant %s.", id)
	}

	return nil
}
