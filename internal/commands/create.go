package commands

import (
	"context"
	"encoding/json"
	"flag"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// createCommand is tenants:create.
type createCommand struct {
	t       Tenancy
	domains []string
	data    string
}

func (*createCommand) Name() string { return "tenants:create" }
func (*createCommand) Description() string {
	return "Create a tenant, with its database, migrations, and seeders"
}

func (*createCommand) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "ID", Description: "The tenant's ID; omit it for a generated UUIDv7"}}
}

func (cmd *createCommand) Flags(flags *flag.FlagSet) {
	flags.Func("domain", "Add this `domain` (or subdomain) to the tenant; repeat it or separate domains with commas", func(value string) error {
		cmd.domains = append(cmd.domains, ids(value)...)
		return nil
	})
	flags.StringVar(&cmd.data, "data", "", "Set the tenant's data to this JSON `object`")
}

func (cmd *createCommand) Run(ctx context.Context, c *console.Console) error {
	nt := tenant.NewTenant{Domains: cmd.domains}
	if len(c.Args) > 0 {
		nt.ID = c.Args[0]
	}
	if cmd.data != "" {
		if err := json.Unmarshal([]byte(cmd.data), &nt.Data); err != nil {
			return console.Usagef("--data isn't a JSON object: %v", err)
		}
	}
	tn, err := cmd.t.Create(ctx, nt)
	if err != nil {
		return err
	}
	c.Successf("Created tenant %s.", tn.ID)

	return nil
}
