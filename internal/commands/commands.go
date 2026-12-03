// Package commands holds the package's console commands, one file each.
// Their names and flags are shared with the Laravel Rust package. The root
// tenancy package registers them; they reach it through the [Tenancy]
// interface.
package commands

import (
	"context"
	"errors"
	"time"

	laravel "go.laravel.com"

	"github.com/yousefkadah/laravel-go-multitenancy/features/maintenance"
	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// Tenancy is what the commands use from the tenancy package;
// *tenancy.Tenancy implements it.
type Tenancy interface {
	Find(ctx context.Context, id string) (*tenant.Tenant, error)
	FindByDomain(ctx context.Context, domain string) (*tenant.Tenant, error)
	All(ctx context.Context) ([]tenant.Tenant, error)
	Select(ctx context.Context, ids []string) ([]tenant.Tenant, error)
	Pending(ctx context.Context) ([]tenant.Tenant, error)
	Domains(ctx context.Context, id string) ([]tenant.Domain, error)
	Create(ctx context.Context, nt tenant.NewTenant) (*tenant.Tenant, error)
	Delete(ctx context.Context, id string) error
	AddDomain(ctx context.Context, id, domain string) (tenant.Domain, error)
	RemoveDomain(ctx context.Context, domain string) error
	EnsureDatabase(ctx context.Context, t *tenant.Tenant) error
	Migrate(ctx context.Context, t *tenant.Tenant, fresh bool) (int, error)
	Rollback(ctx context.Context, t *tenant.Tenant, steps int) (int, error)
	Seed(ctx context.Context, t *tenant.Tenant, names ...string) error
	Initialize(ctx context.Context, t *tenant.Tenant) (context.Context, error)
	End(ctx context.Context) context.Context
	Down(ctx context.Context, t *tenant.Tenant, mode maintenance.Mode) error
	Up(ctx context.Context, t *tenant.Tenant) error
	CreatePending(ctx context.Context, count int) ([]*tenant.Tenant, error)
	ClearPending(ctx context.Context, olderThan time.Duration) (int, error)
}

// Options configure the commands.
type Options struct {
	// PendingCount is how many pending tenants tenants:pending-create keeps
	// when it's given no --count.
	PendingCount int
	// App returns the application, for tenants:run, once tenancy.Install
	// attached it.
	App func() (*laravel.App, bool)
}

// ErrNoApp is returned by commands that need the application that
// tenancy.Install attaches.
var ErrNoApp = errors.New("tenancy: this needs the application: install the package with tenancy.Install(options) instead of listing tenancy.New in Packages")

// All returns the package's console commands.
func All(t Tenancy, o Options) []laravel.Command {
	return []laravel.Command{
		&installCommand{},
		&listCommand{t: t},
		&createCommand{t: t},
		&deleteCommand{t: t},
		&migrateCommand{t: t},
		&migrateCommand{t: t, fresh: true, name: "tenants:migrate-fresh"},
		&rollbackCommand{t: t},
		&seedCommand{t: t},
		&runCommand{t: t, app: o.App},
		&downCommand{t: t},
		&upCommand{t: t},
		&pendingCreateCommand{t: t, pendingCount: o.PendingCount},
		&pendingClearCommand{t: t},
		&domainsCommand{t: t},
		&queueWorkCommand{t: t},
	}
}
