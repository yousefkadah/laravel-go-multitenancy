package tenancy

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/validation"

	"github.com/yousefkadah/laravel-go-multitenancy/singledb"
)

// BelongsToTenant marks a model as owned by a tenant in single-database
// tenancy. Embed it in the model. See [singledb.BelongsToTenant].
type BelongsToTenant = singledb.BelongsToTenant

// ErrOtherTenant is returned when code in one tenant writes another
// tenant's row. It renders as a 404.
var ErrOtherTenant = singledb.ErrOtherTenant

// Query starts a query of model M limited to ctx's tenant. See
// [singledb.Query].
func Query[M any](ctx context.Context) *model.Builder[M] { return singledb.Query[M](ctx) }

// Scope returns a model scope that limits a query to ctx's tenant. See
// [singledb.Scope].
func Scope[M any](ctx context.Context) func(q *model.Builder[M]) *model.Builder[M] {
	return singledb.Scope[M](ctx)
}

// Find returns the model M with key in ctx's tenant. See [singledb.Find].
func Find[M any](ctx context.Context, key any) (M, error) { return singledb.Find[M](ctx, key) }

// ScopeThrough limits child rows to the tenant's parents. See
// [singledb.ScopeThrough].
func ScopeThrough[M any](ctx context.Context, foreignKey, parentTable string) func(q *model.Builder[M]) *model.Builder[M] {
	return singledb.ScopeThrough[M](ctx, foreignKey, parentTable)
}

// Unique is model.Unique limited to ctx's tenant. See [singledb.Unique].
func Unique[M any](column ...string) validation.Rule { return singledb.Unique[M](column...) }

// Exists is model.Exists limited to ctx's tenant. See [singledb.Exists].
func Exists[M any](column ...string) validation.Rule { return singledb.Exists[M](column...) }
