package tenant

import (
	"context"

	"go.laravel.com/db"
)

// scopeKey is the context key of the current tenant.
type scopeKey struct{}

// scope is what a context knows about tenancy: the active tenant (nil once
// tenancy ended) and the central database to return to.
type scope struct {
	tenant  *Tenant
	central *db.DB
}

func scopeOf(ctx context.Context) *scope {
	s, _ := ctx.Value(scopeKey{}).(*scope)

	return s
}

// WithCurrent returns a copy of ctx whose current tenant is t. It only
// records the tenant: tenancy.Initialize calls it and then runs the
// bootstrappers that scope the database, cache, and the rest. central is
// the database to return to; nil keeps the one ctx remembers.
func WithCurrent(ctx context.Context, t *Tenant, central *db.DB) context.Context {
	if central == nil {
		central = remembered(ctx)
	}

	return context.WithValue(ctx, scopeKey{}, &scope{tenant: t, central: central})
}

// WithoutCurrent returns a copy of ctx with no current tenant that still
// remembers the central database.
func WithoutCurrent(ctx context.Context) context.Context {
	return context.WithValue(ctx, scopeKey{}, &scope{central: remembered(ctx)})
}

// remembered returns the central database of ctx, or nil when ctx doesn't
// come from an application, such as in a unit test.
func remembered(ctx context.Context) (central *db.DB) {
	defer func() {
		if recover() != nil {
			central = nil
		}
	}()

	return CentralDB(ctx)
}

// Current returns the tenant that ctx runs in.
func Current(ctx context.Context) (*Tenant, bool) {
	if s := scopeOf(ctx); s != nil && s.tenant != nil {
		return s.tenant, true
	}

	return nil, false
}

// MustCurrent returns the tenant that ctx runs in, or panics with
// [ErrNotInitialized]. Use it in code that only runs on tenant routes.
func MustCurrent(ctx context.Context) *Tenant {
	t, ok := Current(ctx)
	if !ok {
		panic(ErrNotInitialized)
	}

	return t
}

// ID returns the ID of the tenant that ctx runs in, or "".
func ID(ctx context.Context) string {
	if t, ok := Current(ctx); ok {
		return t.ID
	}

	return ""
}

// Initialized reports whether ctx runs in a tenant.
func Initialized(ctx context.Context) bool {
	_, ok := Current(ctx)

	return ok
}

// CentralDB returns the central database of ctx: the one tenancy started
// from, or ctx's database when no tenant was ever initialized.
func CentralDB(ctx context.Context) *db.DB {
	if s := scopeOf(ctx); s != nil && s.central != nil {
		return s.central
	}

	return db.From(ctx)
}

// Central returns a copy of ctx bound to the central database. The tenant
// stays current.
func Central(ctx context.Context) context.Context {
	return CentralDB(ctx).Context(ctx)
}
