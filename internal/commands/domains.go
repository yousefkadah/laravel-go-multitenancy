package commands

import (
	"context"
	"flag"
	"fmt"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// domainsCommand is tenants:domains.
type domainsCommand struct {
	t      Tenancy
	add    []string
	remove []string
}

func (*domainsCommand) Name() string { return "tenants:domains" }
func (*domainsCommand) Description() string {
	return "List, add, or remove the domains of tenants"
}

func (*domainsCommand) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "ID", Description: "The tenant; omit it to list every tenant's domains"}}
}

func (cmd *domainsCommand) Flags(flags *flag.FlagSet) {
	flags.Func("add", "Add this `domain` to the tenant; repeat it or separate domains with commas", func(value string) error {
		cmd.add = append(cmd.add, ids(value)...)
		return nil
	})
	flags.Func("remove", "Remove this `domain`; repeat it or separate domains with commas", func(value string) error {
		cmd.remove = append(cmd.remove, ids(value)...)
		return nil
	})
}

func (cmd *domainsCommand) Run(ctx context.Context, c *console.Console) error {
	id := ""
	if len(c.Args) > 0 {
		id = c.Args[0]
	}
	if len(cmd.add) > 0 && id == "" {
		return console.Usagef("--add needs the tenant's ID")
	}
	for _, domain := range cmd.add {
		if _, err := cmd.t.AddDomain(ctx, id, domain); err != nil {
			return err
		}
		c.Successf("Added %s to tenant %s.", domain, id)
	}
	for _, domain := range cmd.remove {
		if id != "" {
			owner, err := cmd.t.FindByDomain(ctx, domain)
			if err != nil {
				return err
			}
			if owner.ID != id {
				return fmt.Errorf("%s belongs to tenant %s, not %s", domain, owner.ID, id)
			}
		}
		if err := cmd.t.RemoveDomain(ctx, domain); err != nil {
			return err
		}
		c.Successf("Removed %s.", domain)
	}
	if len(cmd.add) > 0 || len(cmd.remove) > 0 {
		return nil
	}

	var selected []tenant.Tenant
	var err error
	if id != "" {
		selected, err = cmd.t.Select(ctx, []string{id})
	} else {
		selected, err = cmd.t.All(ctx)
	}
	if err != nil {
		return err
	}
	var rows [][]string
	for _, tn := range selected {
		domains, err := cmd.t.Domains(ctx, tn.ID)
		if err != nil {
			return err
		}
		for _, d := range domains {
			rows = append(rows, []string{d.Domain, tn.ID})
		}
	}
	if len(rows) == 0 {
		c.Info("There are no domains.")
		return nil
	}
	c.Table([]string{"Domain", "Tenant"}, rows)

	return nil
}
