package tenancy

import (
	"context"
	"errors"

	"github.com/yousefkadah/laravel-go-multitenancy/bootstrapper"
	"go.laravel.com/queue"
)

// SetUpTenantDatabase is the queued lifecycle job that Create dispatches when
// Config.QueueLifecycle is on: it creates, migrates, and seeds the tenant's
// database.
type SetUpTenantDatabase struct {
	TenantID string
}

// JobName keeps the job's name stable.
func (SetUpTenantDatabase) JobName() string { return "tenancy.setup-database" }

// Handle sets up the tenant's database.
func (j SetUpTenantDatabase) Handle(ctx context.Context) error {
	t := From(ctx)
	tenant, err := t.Find(End(ctx), j.TenantID)
	if _, missing := errors.AsType[*NotFoundError](err); missing {
		return queue.Delete()
	}
	if err != nil {
		return err
	}

	return t.SetUpDatabase(End(ctx), tenant)
}

// DeleteTenantDatabase is the queued lifecycle job that Delete dispatches
// when Config.QueueLifecycle is on. It holds a copy of the deleted tenant,
// whose row is already gone.
type DeleteTenantDatabase struct {
	Tenant Tenant
}

// JobName keeps the job's name stable.
func (DeleteTenantDatabase) JobName() string { return "tenancy.delete-database" }

// Handle deletes the tenant's database.
func (j DeleteTenantDatabase) Handle(ctx context.Context) error {
	return From(ctx).DeleteDatabase(End(ctx), &j.Tenant)
}

// TenantAware makes a queued job run in the tenant that dispatched it when
// the job runs on Laravel's own queue:work. Embed it in the job:
//
//	type SendInvoice struct {
//		tenancy.TenantAware
//		InvoiceID int64
//	}
//
// Workers started with tenants:queue-work don't need it: they run every job
// in its tenant, including Laravel's own queued mail, notifications, and
// listeners. A job with a Middleware method of its own lists
// tenancy.JobMiddleware there instead.
type TenantAware struct{}

// Middleware returns the job middleware that restores the tenant.
func (TenantAware) Middleware() []queue.Middleware {
	return []queue.Middleware{JobMiddleware}
}

// JobMiddleware runs the rest of the job in the tenant that dispatched it.
// If that tenant was deleted since, the job is deleted.
func JobMiddleware(ctx context.Context, next func(ctx context.Context) error) error {
	ctx, err := Restore(ctx)
	if _, missing := errors.AsType[*NotFoundError](err); missing {
		return queue.Delete()
	}
	if err != nil {
		return err
	}

	return next(ctx)
}

// Restore returns a copy of ctx that runs in the tenant whose ID a queued
// job's ctx carries, for code that runs from a queue without
// tenants:queue-work, such as a queued listener:
//
//	func SyncInvoice(ctx context.Context, e events.InvoicePaid) error {
//		ctx, err := tenancy.Restore(ctx)
//		// ...
//	}
//
// It returns ctx unchanged when ctx carries no tenant or already runs in
// one.
func Restore(ctx context.Context) (context.Context, error) {
	if Initialized(ctx) {
		return ctx, nil
	}
	id := bootstrapper.QueuedTenant(ctx)
	if id == "" {
		return ctx, nil
	}
	t := From(ctx)
	tenant, err := t.Find(ctx, id)
	if err != nil {
		return ctx, err
	}

	return t.Initialize(ctx, tenant)
}
