package bootstrapper

import (
	"context"
	"errors"

	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// URLGenerator returns the absolute URL of path on a tenant's primary
// domain.
type URLGenerator func(ctx context.Context, t *tenant.Tenant, path string) (string, error)

// URLBootstrapper lets [TenantURL] link to the tenant's own domain from
// code that runs outside its requests, such as a queued job or a command.
// It always runs.
type URLBootstrapper struct {
	Generate URLGenerator
}

// Kind is url.
func (URLBootstrapper) Kind() Kind { return URL }

// Bootstrap stores the generator.
func (b URLBootstrapper) Bootstrap(ctx context.Context, _ *tenant.Tenant) (context.Context, error) {
	return WithValue(ctx, URL, b.Generate), nil
}

// TenantURL returns the absolute URL of path on the primary domain of the
// tenant ctx runs in.
func TenantURL(ctx context.Context, path string) (string, error) {
	generate, ok := Value[URLGenerator](ctx, URL)
	t, current := tenant.Current(ctx)
	if !ok || !current || generate == nil {
		return "", tenant.ErrNotInitialized
	}
	if path == "" {
		return "", errors.New("tenancy: TenantURL needs a path, such as /")
	}

	return generate(ctx, t, path)
}
