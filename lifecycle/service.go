package lifecycle

import (
	"context"

	laravel "go.laravel.com"
)

// Service is the lifecycle of one application's tenants. The tenancy
// package builds it from tenancy.Config and registers it as a service, where
// the queued jobs find it.
type Service struct {
	// Runner does the built-in steps' work.
	Runner *Runner
	// SetUp runs after a tenant is created: create, migrate, and seed its
	// database, as configured, then the extra set-up jobs.
	SetUp Pipeline
	// TearDown runs when a tenant is deleted: delete its database, as
	// configured, then the extra delete jobs.
	TearDown Pipeline
	// Mode is when SetUp and TearDown run.
	Mode ExecutionMode
}

// From returns the Service of ctx's application.
func From(ctx context.Context) *Service {
	return laravel.ServicesOf[*Service](ctx)
}
