package lifecycle

import (
	"context"
	"errors"

	"go.laravel.com/queue"

	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// SetUpTenantDatabase is the queued job that runs the set-up pipeline when
// the lifecycle is [Queued]: it creates, migrates, and seeds the tenant's
// database.
type SetUpTenantDatabase struct {
	TenantID string
}

// JobName keeps the job's name stable.
func (SetUpTenantDatabase) JobName() string { return "tenancy.setup-database" }

// Handle runs the set-up pipeline. A tenant deleted since is skipped.
func (j SetUpTenantDatabase) Handle(ctx context.Context) error {
	s := From(ctx)
	ctx = tenant.Central(ctx)
	t, err := s.Runner.Tenants.Find(ctx, j.TenantID)
	if errors.Is(err, tenant.ErrNotFound) {
		return queue.Delete()
	}
	if err != nil {
		return err
	}

	return s.SetUp.Run(ctx, t)
}

// DeleteTenantDatabase is the queued job that runs the tear-down pipeline
// when the lifecycle is [Queued]. It holds a copy of the deleted tenant,
// whose row is already gone.
type DeleteTenantDatabase struct {
	Tenant tenant.Tenant
}

// JobName keeps the job's name stable.
func (DeleteTenantDatabase) JobName() string { return "tenancy.delete-database" }

// Handle runs the tear-down pipeline.
func (j DeleteTenantDatabase) Handle(ctx context.Context) error {
	return From(ctx).TearDown.Run(tenant.Central(ctx), &j.Tenant)
}
