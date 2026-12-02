package tenancy

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/log"
)

// stateKey is the context key of the tenancy state.
type stateKey struct{}

// state is what a context knows about tenancy: the active tenant (nil once
// tenancy ended) and the central database to return to.
type state struct {
	t       *Tenancy
	tenant  *Tenant
	central *db.DB
	// scoped lists the bootstrappers that ran, by name.
	scoped map[string]bool
}

// hiddenTenantKey is the hidden log value that carries the tenant's ID into
// queued jobs. The Laravel Rust package uses the same name.
const hiddenTenantKey = "tenancy_tenant"

func stateOf(ctx context.Context) *state {
	st, _ := ctx.Value(stateKey{}).(*state)

	return st
}

// Current returns the tenant that ctx runs in.
func Current(ctx context.Context) (*Tenant, bool) {
	if st := stateOf(ctx); st != nil && st.tenant != nil {
		return st.tenant, true
	}

	return nil, false
}

// MustCurrent returns the tenant that ctx runs in, or panics. Use it in code
// that only runs on tenant routes.
func MustCurrent(ctx context.Context) *Tenant {
	tenant, ok := Current(ctx)
	if !ok {
		panic("tenancy: no tenant is active: run this code on a tenant route, in a tenant's job, or inside tenancy.Run")
	}

	return tenant
}

// ID returns the ID of the tenant that ctx runs in, or "".
func ID(ctx context.Context) string {
	if tenant, ok := Current(ctx); ok {
		return tenant.ID
	}

	return ""
}

// Initialized reports whether ctx runs in a tenant.
func Initialized(ctx context.Context) bool {
	_, ok := Current(ctx)

	return ok
}

// scopedBy reports whether the bootstrapper name ran for ctx's tenant.
func scopedBy(ctx context.Context, name string) bool {
	st := stateOf(ctx)

	return st != nil && st.tenant != nil && st.scoped[name]
}

// Initialize returns a copy of ctx that runs in tenant: its queries use the
// tenant's database, its cache keys the tenant's prefix, its queued jobs run
// in the tenant, and its log lines carry the tenant. Identification
// middleware calls it for you; call it yourself for code that starts
// outside a request, such as a command:
//
//	ctx, err := tenancy.Initialize(ctx, tenant)
//
// If ctx already runs in another tenant, that tenant's scope ends first.
func Initialize(ctx context.Context, tenant *Tenant) (context.Context, error) {
	return From(ctx).Initialize(ctx, tenant)
}

// Initialize is the method behind the package's [Initialize] function.
func (t *Tenancy) Initialize(ctx context.Context, tenant *Tenant) (context.Context, error) {
	if tenant == nil {
		return ctx, errors.New("tenancy: Initialize is given no tenant")
	}
	if current, ok := Current(ctx); ok {
		if current.ID == tenant.ID {
			return ctx, nil
		}
		ctx = t.end(ctx, false)
	}

	central := centralDB(ctx)
	if err := event.Dispatch(ctx, InitializingTenancy{Tenant: tenant}); err != nil {
		return ctx, err
	}
	st := &state{t: t, tenant: tenant, central: central, scoped: map[string]bool{}}
	ctx = context.WithValue(ctx, stateKey{}, st)
	ctx = log.With(ctx, "tenant", tenant.ID)
	for _, boot := range t.bootstrappers() {
		next, err := boot.Bootstrap(ctx, tenant)
		if err != nil {
			return ctx, fmt.Errorf("tenancy: the %s bootstrapper couldn't start tenant %s: %w", boot.Name(), tenant.ID, err)
		}
		ctx = next
		st.scoped[boot.Name()] = true
	}
	if err := event.Dispatch(ctx, TenancyInitialized{Tenant: tenant}); err != nil {
		return ctx, err
	}

	return ctx, nil
}

// End returns a copy of ctx that runs centrally again: its queries use the
// central database and its jobs no longer carry the tenant.
func End(ctx context.Context) context.Context {
	st := stateOf(ctx)
	if st == nil || st.tenant == nil {
		return ctx
	}

	return st.t.end(ctx, true)
}

func (t *Tenancy) end(ctx context.Context, dispatch bool) context.Context {
	st := stateOf(ctx)
	tenant := st.tenant
	if dispatch {
		_ = event.Dispatch(ctx, EndingTenancy{Tenant: tenant})
	}
	for _, boot := range t.bootstrappers() {
		if reverter, ok := boot.(Reverter); ok && st.scoped[boot.Name()] {
			ctx = reverter.Revert(ctx)
		}
	}
	ctx = st.central.Context(ctx)
	ctx = log.WithoutHidden(log.Without(ctx, "tenant"), hiddenTenantKey)
	ctx = context.WithValue(ctx, stateKey{}, &state{t: t, central: st.central})
	if dispatch {
		_ = event.Dispatch(ctx, TenancyEnded{Tenant: tenant})
	}

	return ctx
}

// Run runs fn in tenant and returns its error:
//
//	err := tenancy.Run(ctx, tenant, func(ctx context.Context) error {
//		return model.Create(ctx, &models.Project{Name: "Onboarding"})
//	})
func Run(ctx context.Context, tenant *Tenant, fn func(ctx context.Context) error) error {
	tctx, err := Initialize(ctx, tenant)
	if err != nil {
		return err
	}

	return fn(tctx)
}

// RunFor finds the tenant with id and runs fn in it.
func RunFor(ctx context.Context, id string, fn func(ctx context.Context) error) error {
	tenant, err := From(ctx).Find(ctx, id)
	if err != nil {
		return err
	}

	return Run(ctx, tenant, fn)
}

// RunForEach runs fn in each tenant whose ID is in ids, or in every tenant
// when ids is empty, one after another. It stops at the first error.
func RunForEach(ctx context.Context, ids []string, fn func(ctx context.Context, tenant *Tenant) error) error {
	t := From(ctx)
	tenants, err := t.Select(ctx, ids)
	if err != nil {
		return err
	}
	for i := range tenants {
		tenant := &tenants[i]
		if err := Run(ctx, tenant, func(ctx context.Context) error { return fn(ctx, tenant) }); err != nil {
			return fmt.Errorf("tenant %s: %w", tenant.ID, err)
		}
	}

	return nil
}

// Central returns a copy of ctx that runs on the central database, such as
// to read a central table from a tenant request. The tenant stays
// identified: [Current] still returns it.
func Central(ctx context.Context) context.Context {
	return centralDB(ctx).Context(ctx)
}

// RunCentral runs fn on the central database. See [Central].
func RunCentral(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(Central(ctx))
}

// centralDB returns the central database of ctx: the one tenancy started
// from, or ctx's database when no tenant was ever initialized.
func centralDB(ctx context.Context) *db.DB {
	if st := stateOf(ctx); st != nil && st.central != nil {
		return st.central
	}

	return db.From(ctx)
}
