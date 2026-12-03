package bootstrapper

import (
	"context"

	"go.laravel.com/log"

	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// LogBootstrapper adds the tenant's ID to every log line written with ctx,
// as the tenant attribute. It always runs.
type LogBootstrapper struct{}

// Kind is log.
func (LogBootstrapper) Kind() Kind { return Log }

// Bootstrap adds the tenant attribute.
func (LogBootstrapper) Bootstrap(ctx context.Context, t *tenant.Tenant) (context.Context, error) {
	return log.With(ctx, "tenant", t.ID), nil
}

// Revert removes the tenant attribute.
func (LogBootstrapper) Revert(ctx context.Context) context.Context {
	return log.Without(ctx, "tenant")
}
