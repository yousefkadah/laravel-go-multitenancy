package commands

import (
	"context"
	"flag"
	"strings"
	"time"

	"go.laravel.com/console"

	"github.com/yousefkadah/laravel-go-multitenancy/features/maintenance"
)

// listCommand is tenants:list.
type listCommand struct {
	t       Tenancy
	pending bool
}

func (*listCommand) Name() string        { return "tenants:list" }
func (*listCommand) Description() string { return "List the tenants and their domains" }

func (cmd *listCommand) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&cmd.pending, "pending", false, "List the pending tenants instead")
}

func (cmd *listCommand) Run(ctx context.Context, c *console.Console) error {
	list := cmd.t.All
	if cmd.pending {
		list = cmd.t.Pending
	}
	found, err := list(ctx)
	if err != nil {
		return err
	}
	if len(found) == 0 {
		c.Info("There are no tenants.")
		return nil
	}
	rows := make([][]string, 0, len(found))
	for i := range found {
		tn := &found[i]
		domains, err := cmd.t.Domains(ctx, tn.ID)
		if err != nil {
			return err
		}
		names := make([]string, len(domains))
		for j, d := range domains {
			names[j] = d.Domain
		}
		status := "active"
		if _, down := maintenance.Of(tn); down {
			status = "maintenance"
		} else if tn.Pending() {
			status = "pending"
		}
		rows = append(rows, []string{tn.ID, strings.Join(names, ", "), status, tn.CreatedAt.Format(time.DateTime)})
	}
	c.Table([]string{"ID", "Domains", "Status", "Created"}, rows)

	return nil
}
