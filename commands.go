package tenancy

import (
	"context"

	laravel "go.laravel.com"

	"github.com/yousefkadah/laravel-go-multitenancy/internal/commands"
)

// commands returns the package's console commands. Their names and flags are
// shared with the Laravel Rust package.
func (t *Tenancy) commands() []laravel.Command {
	return commands.All(t, commands.Options{
		PendingCount: t.Config().PendingCount,
		App:          t.application,
	})
}

// EnsureDatabase creates the tenant's database when it's missing, such as
// for a tenant created with TENANCY_CREATE_DATABASE off. tenants:migrate
// calls it.
func (t *Tenancy) EnsureDatabase(ctx context.Context, tn *Tenant) error {
	return t.lifecycle().Runner.EnsureDatabase(ctx, tn)
}

// End is the method behind the package's [End] function.
func (t *Tenancy) End(ctx context.Context) context.Context {
	if !Initialized(ctx) {
		return ctx
	}

	return t.end(ctx, true)
}
