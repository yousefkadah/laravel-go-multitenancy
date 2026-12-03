package bootstrapper

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// Bootstrapper makes one part of the application tenant-aware when tenancy
// initializes. Bootstrap returns a copy of ctx scoped to the tenant. Add
// your own with tenancy.Config.ExtraBootstrappers:
//
//	type SearchPrefix struct{}
//
//	func (SearchPrefix) Kind() bootstrapper.Kind { return "search" }
//
//	func (SearchPrefix) Bootstrap(ctx context.Context, t *tenant.Tenant) (context.Context, error) {
//		return search.WithPrefix(ctx, "tenant_"+t.ID+"_"), nil
//	}
type Bootstrapper interface {
	// Kind names the bootstrapper, such as database.
	Kind() Kind
	// Bootstrap returns a copy of ctx scoped to t.
	Bootstrap(ctx context.Context, t *tenant.Tenant) (context.Context, error)
}

// Reverter is a [Bootstrapper] that undoes its scope when tenancy ends.
type Reverter interface {
	Revert(ctx context.Context) context.Context
}

// Registry maps kinds to their bootstrappers.
type Registry map[Kind]Bootstrapper

// Select returns the bootstrappers of kinds and of [AlwaysOn], in the order
// of [Kinds]. Kinds without a bootstrapper are skipped.
func (r Registry) Select(kinds []Kind) []Bootstrapper {
	var out []Bootstrapper
	for _, kind := range Kinds {
		if !slices.Contains(kinds, kind) && !slices.Contains(AlwaysOn, kind) {
			continue
		}
		if b, ok := r[kind]; ok {
			out = append(out, b)
		}
	}

	return out
}

// activeKey is the context key of the bootstrappers that ran.
type activeKey struct{}

// active is the kinds that ran for a tenant.
type active struct {
	tenant string
	kinds  map[Kind]bool
}

// Run runs boots for t in order and returns ctx scoped by each, recording
// which kinds ran for [Active]. ctx must already run in t
// (tenant.WithCurrent).
func Run(ctx context.Context, t *tenant.Tenant, boots []Bootstrapper) (context.Context, error) {
	a := &active{tenant: t.ID, kinds: map[Kind]bool{}}
	ctx = context.WithValue(ctx, activeKey{}, a)
	for _, b := range boots {
		next, err := b.Bootstrap(ctx, t)
		if err != nil {
			return ctx, fmt.Errorf("tenancy: the %s bootstrapper couldn't start tenant %s: %w", b.Kind(), t.ID, err)
		}
		ctx = next
		a.kinds[b.Kind()] = true
	}

	return ctx, nil
}

// Revert reverts the bootstrappers of boots that ran, newest first, and
// forgets that they ran.
func Revert(ctx context.Context, boots []Bootstrapper) context.Context {
	for _, b := range slices.Backward(boots) {
		if reverter, ok := b.(Reverter); ok && Active(ctx, b.Kind()) {
			ctx = reverter.Revert(ctx)
		}
	}

	return context.WithValue(ctx, activeKey{}, (*active)(nil))
}

// Active reports whether the bootstrapper of kind ran for the tenant ctx
// runs in.
func Active(ctx context.Context, kind Kind) bool {
	a, _ := ctx.Value(activeKey{}).(*active)

	return a != nil && a.kinds[kind] && a.tenant == tenant.ID(ctx)
}

// valueKey is the context key of a bootstrapper's value.
type valueKey struct{ kind Kind }

// WithValue returns a copy of ctx that holds v for the bootstrapper of
// kind, such as the tenant's cache prefix. Bootstrappers of your own can
// use it too.
func WithValue(ctx context.Context, kind Kind, v any) context.Context {
	return context.WithValue(ctx, valueKey{kind}, v)
}

// Value returns the value the bootstrapper of kind stored in ctx, if that
// bootstrapper ran for ctx's tenant.
func Value[T any](ctx context.Context, kind Kind) (T, bool) {
	var zero T
	if !Active(ctx, kind) {
		return zero, false
	}
	v, ok := ctx.Value(valueKey{kind}).(T)

	return v, ok
}

// replaceTenant replaces %tenant% in pattern with id.
func replaceTenant(pattern, id string) string {
	return strings.ReplaceAll(pattern, "%tenant%", id)
}
