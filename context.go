package tenancy

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/event"

	"github.com/yousefkadah/laravel-go-multitenancy/bootstrapper"
	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// Initialize returns a copy of ctx that runs in tenant: its queries use the
// tenant's database, its cache keys the tenant's prefix, its queued jobs run
// in the tenant, and its log lines carry the tenant. Identification
// middleware calls it for you; call it yourself for code that starts
// outside a request, such as a command:
//
//	ctx, err := tenancy.Initialize(ctx, tenant)
//
// If ctx already runs in another tenant, that tenant's scope ends first.
func Initialize(ctx context.Context, t *Tenant) (context.Context, error) {
	return From(ctx).Initialize(ctx, t)
}

// Initialize is the method behind the package's [Initialize] function.
func (t *Tenancy) Initialize(ctx context.Context, tn *Tenant) (context.Context, error) {
	if tn == nil {
		return ctx, errors.New("tenancy: Initialize is given no tenant")
	}
	if current, ok := Current(ctx); ok {
		if current.ID == tn.ID {
			return ctx, nil
		}
		ctx = t.end(ctx, false)
	}

	if err := event.Dispatch(ctx, InitializingTenancy{Tenant: tn}); err != nil {
		return ctx, err
	}
	ctx = tenant.WithCurrent(ctx, tn, nil)
	ctx, err := bootstrapper.Run(ctx, tn, t.bootstrappers())
	if err != nil {
		return ctx, err
	}
	if err := event.Dispatch(ctx, TenancyInitialized{Tenant: tn}); err != nil {
		return ctx, err
	}

	return ctx, nil
}

// End returns a copy of ctx that runs centrally again: its queries use the
// central database and its jobs no longer carry the tenant.
func End(ctx context.Context) context.Context {
	if !Initialized(ctx) {
		return ctx
	}

	return From(ctx).end(ctx, true)
}

func (t *Tenancy) end(ctx context.Context, dispatch bool) context.Context {
	tn, _ := Current(ctx)
	if dispatch {
		_ = event.Dispatch(ctx, EndingTenancy{Tenant: tn})
	}
	ctx = bootstrapper.Revert(ctx, t.bootstrappers())
	ctx = tenant.CentralDB(ctx).Context(ctx)
	ctx = tenant.WithoutCurrent(ctx)
	if dispatch {
		_ = event.Dispatch(ctx, TenancyEnded{Tenant: tn})
	}

	return ctx
}

// Run runs fn in tenant and returns its error:
//
//	err := tenancy.Run(ctx, tenant, func(ctx context.Context) error {
//		return model.Create(ctx, &models.Project{Name: "Onboarding"})
//	})
func Run(ctx context.Context, t *Tenant, fn func(ctx context.Context) error) error {
	tctx, err := Initialize(ctx, t)
	if err != nil {
		return err
	}

	return fn(tctx)
}

// RunFor finds the tenant with id and runs fn in it.
func RunFor(ctx context.Context, id string, fn func(ctx context.Context) error) error {
	t, err := From(ctx).Find(ctx, id)
	if err != nil {
		return err
	}

	return Run(ctx, t, fn)
}

// RunForEach runs fn in each tenant whose ID is in ids, or in every tenant
// when ids is empty, one after another. It stops at the first error.
func RunForEach(ctx context.Context, ids []string, fn func(ctx context.Context, t *Tenant) error) error {
	tenants, err := From(ctx).Select(ctx, ids)
	if err != nil {
		return err
	}
	for i := range tenants {
		t := &tenants[i]
		if err := Run(ctx, t, func(ctx context.Context) error { return fn(ctx, t) }); err != nil {
			return fmt.Errorf("tenant %s: %w", t.ID, err)
		}
	}

	return nil
}
