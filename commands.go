package tenancy

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/console"
)

// commands returns the package's console commands. Their names and flags are
// shared with the Laravel Rust package.
func (t *Tenancy) commands() []laravel.Command {
	return []laravel.Command{
		&installCommand{t: t},
		&listCommand{t: t},
		&createCommand{t: t},
		&deleteCommand{t: t},
		&migrateCommand{t: t},
		&migrateCommand{t: t, fresh: true, name: "tenants:migrate-fresh"},
		&rollbackCommand{t: t},
		&seedCommand{t: t},
		&runCommand{t: t},
		&downCommand{t: t},
		&upCommand{t: t},
		&pendingCreateCommand{t: t},
		&pendingClearCommand{t: t},
		&domainsCommand{t: t},
		&queueWorkCommand{t: t},
	}
}

// ids splits a comma separated list of tenant IDs, keeping their case.
func ids(value string) []string {
	var out []string
	for part := range strings.SplitSeq(value, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}

	return out
}

// selection holds the flags every per-tenant command shares: --tenants,
// --skip-failing, and --parallel.
type selection struct {
	tenants     string
	skipFailing bool
	parallel    int
}

func (s *selection) register(flags *flag.FlagSet) {
	flags.StringVar(&s.tenants, "tenants", "", "Run for the tenants with these comma separated `ids` (every tenant when omitted)")
	flags.BoolVar(&s.skipFailing, "skip-failing", false, "Go on with the other tenants when one fails")
	flags.IntVar(&s.parallel, "parallel", 1, "Run for this `count` of tenants at the same time")
}

// each runs fn for every selected tenant and prints each result. Without
// --skip-failing it starts no more tenants after one fails.
func (s *selection) each(ctx context.Context, t *Tenancy, c *console.Console, fn func(ctx context.Context, tenant *Tenant) (string, error)) error {
	selected, err := t.Select(ctx, ids(s.tenants))
	if err != nil {
		return err
	}
	if len(selected) == 0 {
		c.Info("There are no tenants.")
		return nil
	}

	var (
		printing sync.Mutex
		failed   []string
		stopped  atomic.Bool
		running  sync.WaitGroup
	)
	slots := make(chan struct{}, max(s.parallel, 1))
	for i := range selected {
		tenant := &selected[i]
		if stopped.Load() || ctx.Err() != nil {
			break
		}
		slots <- struct{}{}
		if stopped.Load() {
			<-slots
			break
		}
		running.Go(func() {
			defer func() { <-slots }()
			message, err := fn(End(ctx), tenant)
			printing.Lock()
			defer printing.Unlock()
			if err != nil {
				failed = append(failed, tenant.ID)
				c.Errorf("%s: %v", tenant.ID, err)
				if !s.skipFailing {
					stopped.Store(true)
				}
				return
			}
			c.Successf("%s: %s", tenant.ID, message)
		})
	}
	running.Wait()

	switch {
	case len(failed) == 0:
		return ctx.Err()
	case !s.skipFailing:
		c.Error("Stopped after a tenant failed. Pass --skip-failing to go on with the other tenants.")
	default:
		c.Errorf("%d of %d tenants failed: %s", len(failed), len(selected), strings.Join(failed, ", "))
	}

	return console.Exit(1)
}

// installCommand is tenancy:install.
type installCommand struct {
	t *Tenancy
}

func (*installCommand) Name() string { return "tenancy:install" }
func (*installCommand) Description() string {
	return "Create the tenant routes and tenant migrations files, and show how to finish installing"
}

func (cmd *installCommand) Run(ctx context.Context, c *console.Console) error {
	module := modulePath()
	files := []struct{ path, body string }{
		{"routes/tenant.go", tenantRoutesFile(module)},
		{"database/migrations/tenant/migrations.go", tenantMigrationsFile},
	}
	for _, file := range files {
		created, err := writeIfMissing(file.path, file.body)
		switch {
		case err != nil:
			return err
		case created:
			c.Successf("Created %s.", file.path)
		default:
			c.Infof("%s already exists.", file.path)
		}
	}
	added, err := appendEnv(".env.example")
	if err != nil {
		return err
	}
	if added {
		c.Success("Added the TENANCY_* settings to .env.example.")
	}
	c.NewLine()
	c.Note("Finish installing in bootstrap/app.go", installInstructions(module))

	return nil
}

// listCommand is tenants:list.
type listCommand struct {
	t       *Tenancy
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
		tenant := &found[i]
		domains, err := cmd.t.Domains(ctx, tenant.ID)
		if err != nil {
			return err
		}
		names := make([]string, len(domains))
		for j, d := range domains {
			names[j] = d.Domain
		}
		status := "active"
		if _, down := MaintenanceOf(tenant); down {
			status = "maintenance"
		} else if tenant.Pending() {
			status = "pending"
		}
		rows = append(rows, []string{tenant.ID, strings.Join(names, ", "), status, tenant.CreatedAt.Format(time.DateTime)})
	}
	c.Table([]string{"ID", "Domains", "Status", "Created"}, rows)

	return nil
}

// createCommand is tenants:create.
type createCommand struct {
	t       *Tenancy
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
	nt := NewTenant{Domains: cmd.domains}
	if len(c.Args) > 0 {
		nt.ID = c.Args[0]
	}
	if cmd.data != "" {
		if err := json.Unmarshal([]byte(cmd.data), &nt.Data); err != nil {
			return console.Usagef("--data isn't a JSON object: %v", err)
		}
	}
	tenant, err := cmd.t.Create(ctx, nt)
	if err != nil {
		return err
	}
	c.Successf("Created tenant %s.", tenant.ID)

	return nil
}

// deleteCommand is tenants:delete.
type deleteCommand struct {
	t     *Tenancy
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

// migrateCommand is tenants:migrate and tenants:migrate-fresh.
type migrateCommand struct {
	t     *Tenancy
	name  string
	fresh bool
	seed  bool
	selection
}

func (cmd *migrateCommand) Name() string { return cmpOr(cmd.name, "tenants:migrate") }

func (cmd *migrateCommand) Description() string {
	if cmd.name != "" {
		return "Drop every table of tenant databases and run the tenant migrations"
	}

	return "Run the tenant migrations on tenant databases"
}

func (cmd *migrateCommand) Flags(flags *flag.FlagSet) {
	cmd.register(flags)
	if cmd.name == "" {
		flags.BoolVar(&cmd.fresh, "fresh", false, "Drop every table first")
	}
	flags.BoolVar(&cmd.seed, "seed", false, "Run the tenant seeders after migrating")
}

func (cmd *migrateCommand) Run(ctx context.Context, c *console.Console) error {
	return cmd.each(ctx, cmd.t, c, func(ctx context.Context, tenant *Tenant) (string, error) {
		if !cmd.fresh {
			if err := cmd.t.ensureDatabase(ctx, tenant); err != nil {
				return "", err
			}
		}
		ran, err := cmd.t.Migrate(ctx, tenant, cmd.fresh)
		if err != nil {
			return "", err
		}
		message := fmt.Sprintf("ran %d %s", ran, plural(ran, "migration"))
		if cmd.seed {
			if err := cmd.t.Seed(ctx, tenant); err != nil {
				return "", err
			}
			message += " and seeded"
		}

		return message, nil
	})
}

// ensureDatabase creates the tenant's database when it's missing, so
// tenants:migrate works for tenants created with TENANCY_CREATE_DATABASE off.
func (t *Tenancy) ensureDatabase(ctx context.Context, tenant *Tenant) error {
	if !t.managesDatabase(tenant) {
		return nil
	}
	if exists, err := t.DatabaseExists(ctx, tenant); err != nil || exists {
		return err
	}

	return t.CreateDatabase(ctx, tenant)
}

// rollbackCommand is tenants:rollback.
type rollbackCommand struct {
	t     *Tenancy
	steps int
	selection
}

func (*rollbackCommand) Name() string { return "tenants:rollback" }
func (*rollbackCommand) Description() string {
	return "Roll back the last batch of tenant migrations on tenant databases"
}

func (cmd *rollbackCommand) Flags(flags *flag.FlagSet) {
	cmd.register(flags)
	flags.IntVar(&cmd.steps, "step", 1, "Roll back this `count` of batches")
}

func (cmd *rollbackCommand) Run(ctx context.Context, c *console.Console) error {
	return cmd.each(ctx, cmd.t, c, func(ctx context.Context, tenant *Tenant) (string, error) {
		undone, err := cmd.t.Rollback(ctx, tenant, cmd.steps)
		if err != nil {
			return "", err
		}

		return fmt.Sprintf("rolled back %d %s", undone, plural(undone, "migration")), nil
	})
}

// seedCommand is tenants:seed.
type seedCommand struct {
	t       *Tenancy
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
	return cmd.each(ctx, cmd.t, c, func(ctx context.Context, tenant *Tenant) (string, error) {
		if err := cmd.t.Seed(ctx, tenant, ids(cmd.classes)...); err != nil {
			return "", err
		}

		return "seeded", nil
	})
}

// runCommand is tenants:run.
type runCommand struct {
	t *Tenancy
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
	app, ok := cmd.t.application()
	if !ok {
		return errNoApp
	}
	if strings.HasPrefix(c.Args[0], "tenants:run") {
		return console.Usagef("tenants:run can't run itself")
	}
	if cmd.parallel > 1 {
		return console.Usagef("tenants:run runs commands one tenant at a time: drop --parallel")
	}
	args := slices.Clone(c.Args)

	return cmd.each(ctx, cmd.t, c, func(ctx context.Context, tenant *Tenant) (string, error) {
		c.Infof("Running %s for tenant %s.", args[0], tenant.ID)
		tctx, err := cmd.t.Initialize(ctx, tenant)
		if err != nil {
			return "", err
		}
		defer cmd.t.end(tctx, true)
		if err := app.Call(tctx, c, args...); err != nil {
			return "", err
		}

		return "done", nil
	})
}

// downCommand is tenants:down.
type downCommand struct {
	t       *Tenancy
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
	mode := Maintenance{Message: cmd.message, Retry: cmd.retry, Secret: cmd.secret, Allowed: ids(cmd.allow)}

	return cmd.each(ctx, cmd.t, c, func(ctx context.Context, tenant *Tenant) (string, error) {
		return "in maintenance mode", cmd.t.Down(ctx, tenant, mode)
	})
}

// upCommand is tenants:up.
type upCommand struct {
	t *Tenancy
	selection
}

func (*upCommand) Name() string        { return "tenants:up" }
func (*upCommand) Description() string { return "Take tenants out of maintenance mode" }

func (cmd *upCommand) Flags(flags *flag.FlagSet) { cmd.register(flags) }

func (cmd *upCommand) Run(ctx context.Context, c *console.Console) error {
	return cmd.each(ctx, cmd.t, c, func(ctx context.Context, tenant *Tenant) (string, error) {
		return "live", cmd.t.Up(ctx, tenant)
	})
}

// pendingCreateCommand is tenants:pending-create.
type pendingCreateCommand struct {
	t     *Tenancy
	count int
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
		want = cmd.t.Config().PendingCount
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

// pendingClearCommand is tenants:pending-clear.
type pendingClearCommand struct {
	t         *Tenancy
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

// domainsCommand is tenants:domains.
type domainsCommand struct {
	t      *Tenancy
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

	var selected []Tenant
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
	for _, tenant := range selected {
		domains, err := cmd.t.Domains(ctx, tenant.ID)
		if err != nil {
			return err
		}
		for _, d := range domains {
			rows = append(rows, []string{d.Domain, tenant.ID})
		}
	}
	if len(rows) == 0 {
		c.Info("There are no domains.")
		return nil
	}
	c.Table([]string{"Domain", "Tenant"}, rows)

	return nil
}

func plural(n int, word string) string {
	if n == 1 {
		return word
	}

	return word + "s"
}
