// Package pending keeps pending tenants: tenants whose database is
// created, migrated, and seeded ahead of time, so sign-up can claim one
// instantly.
package pending

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/event"

	"github.com/yousefkadah/laravel-go-multitenancy/events"
	"github.com/yousefkadah/laravel-go-multitenancy/features"
	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// Create creates count pending tenants: tenants whose database is
// created, migrated, and seeded ahead of time, so sign-up can claim one with
// [Pull] instantly. All and Select leave them out.
func Create(ctx context.Context, t features.Tenancy, count int) ([]*tenant.Tenant, error) {
	created := make([]*tenant.Tenant, 0, count)
	for range count {
		tn, err := t.Create(ctx, tenant.NewTenant{Data: map[string]any{tenant.DataPending: time.Now().UTC().Format(time.RFC3339)}})
		if err != nil {
			return created, err
		}
		created = append(created, tn)
		if err := event.Dispatch(tenant.Central(ctx), events.PendingTenantCreated{Tenant: tn}); err != nil {
			return created, err
		}
	}

	return created, nil
}

// List returns the pending tenants, oldest first.
func List(ctx context.Context, t features.Tenancy) ([]tenant.Tenant, error) {
	return t.Repository().Pending(ctx)
}

// Pull claims the oldest pending tenant, gives it nt's data and
// domains, and returns it. With no pending tenant, it creates the tenant
// as Create does. A pulled tenant keeps the ID it was created with, so
// nt.ID must be empty.
func Pull(ctx context.Context, t features.Tenancy, nt tenant.NewTenant) (*tenant.Tenant, error) {
	if nt.ID != "" {
		return nil, errors.New("tenancy: PullPending keeps the pending tenant's ID: leave NewTenant.ID empty")
	}
	names, err := tenant.NormalizeDomains(nt.Domains)
	if err != nil {
		return nil, err
	}
	cctx := tenant.Central(ctx)
	pulled, err := t.Repository().ClaimPending(cctx, nt.Data, names)
	if err != nil {
		return nil, err
	}
	if pulled == nil {
		return t.Create(ctx, nt)
	}
	t.Forget(pulled.ID)
	if err := event.Dispatch(cctx, events.PendingTenantPulled{Tenant: pulled}); err != nil {
		return pulled, err
	}
	if err := event.Dispatch(cctx, events.TenantUpdated{Tenant: pulled}); err != nil {
		return pulled, err
	}
	for _, domain := range pulled.Domains {
		if err := event.Dispatch(cctx, events.DomainCreated{Tenant: pulled, Domain: domain}); err != nil {
			return pulled, err
		}
	}

	return pulled, nil
}

// Clear deletes the pending tenants created before olderThan ago
// (every pending tenant when olderThan is zero), with their databases, and
// returns how many it deleted.
func Clear(ctx context.Context, t features.Tenancy, olderThan time.Duration) (int, error) {
	pending, err := List(ctx, t)
	if err != nil {
		return 0, err
	}
	cutoff := time.Now().Add(-olderThan)
	deleted := 0
	for _, tn := range pending {
		if olderThan > 0 && tn.CreatedAt.After(cutoff) {
			continue
		}
		if err := t.Delete(ctx, tn.ID); err != nil {
			return deleted, err
		}
		deleted++
	}

	return deleted, nil
}
