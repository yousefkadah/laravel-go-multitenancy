// Package features holds the optional features of the tenancy package,
// one folder each: impersonation, maintenance, pending, assets, settings,
// universal, and redirect.
//
// A [Feature] is listed in tenancy.Config.Features and registers what it
// needs (routes, migrations, services, view functions) with the
// application. At run time, features reach the package through the small
// [Tenancy] interface, so they never import the root package.
package features

import (
	"context"

	laravel "go.laravel.com"

	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// Feature is an optional feature, listed in tenancy.Config.Features.
// Register adds its routes, migrations, services, and view functions to
// the application.
type Feature interface {
	Register(app *laravel.Registrar) error
}

// Tenancy is what features use from the tenancy package; *tenancy.Tenancy
// implements it.
type Tenancy interface {
	// Find returns the tenant with id.
	Find(ctx context.Context, id string) (*tenant.Tenant, error)
	// Create creates a tenant and runs its set-up pipeline.
	Create(ctx context.Context, nt tenant.NewTenant) (*tenant.Tenant, error)
	// Update saves the tenant's data.
	Update(ctx context.Context, t *tenant.Tenant) error
	// Delete deletes the tenant and runs its tear-down pipeline.
	Delete(ctx context.Context, id string) error
	// Repository loads and saves tenants.
	Repository() tenant.Repository
	// Forget forgets the cached lookups of the tenant with id.
	Forget(id string)
	// URL returns the absolute URL of path on the tenant's primary domain.
	URL(ctx context.Context, t *tenant.Tenant, path string) (string, error)
}

// TenancyOf returns the tenancy package of ctx's application.
func TenancyOf(ctx context.Context) Tenancy {
	return laravel.ServicesOf[Tenancy](ctx)
}

// Service returns the service of type T that a feature registered, and
// whether the application has it.
func Service[T any](ctx context.Context) (service T, ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()

	return laravel.ServicesOf[T](ctx), true
}
