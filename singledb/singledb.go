// Package singledb is single-database tenancy: every tenant's rows share
// one table with a tenant_id column. Embed [BelongsToTenant] in a model to
// fill and guard tenant_id automatically, and read through [Query] (or
// [Scope]) to see only the current tenant's rows. The root tenancy package
// re-exports everything here (singledb.BelongsToTenant, tenancy.Query).
package singledb

import (
	"context"

	"fmt"
	"regexp"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"

	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// BelongsToTenant marks a model as owned by a tenant in single-database
// tenancy, where every tenant's rows share one table with a tenant_id
// column. Embed it in the model:
//
//	type Project struct {
//		ID int64 `json:"id"`
//		singledb.BelongsToTenant
//		Name string `json:"name"`
//	}
//
// Inside a tenant, creating the model fills tenant_id automatically, and
// updating or deleting another tenant's row fails with ErrOtherTenant.
// Laravel Go models have no global scopes, so read through [Query] (or
// [Scope]) to see only the current tenant's rows:
//
//	projects, err := singledb.Query[models.Project](r).Get(r)
//
// A model that defines its own Creating, Updating, or Deleting hook hides
// the embedded one: call it from yours, as in p.BelongsToTenant.Creating(ctx).
type BelongsToTenant struct {
	TenantID string `json:"tenant_id" db:"tenant_id"`
}

// ErrOtherTenant is returned when code in one tenant writes another
// tenant's row. It renders as a 404, so it doesn't reveal that the row
// exists.
var ErrOtherTenant = &otherTenantError{}

type otherTenantError struct{}

// Error describes the error.
func (*otherTenantError) Error() string {
	return "tenancy: the row belongs to another tenant"
}

// StatusCode makes the error a 404.
func (*otherTenantError) StatusCode() int { return 404 }

// Creating fills tenant_id with the current tenant's ID.
func (b *BelongsToTenant) Creating(ctx context.Context) error {
	id := tenant.ID(ctx)
	switch {
	case id == "":
		return nil
	case b.TenantID == "":
		b.TenantID = id
	case b.TenantID != id:
		return ErrOtherTenant
	}

	return nil
}

// Updating refuses to update another tenant's row or to move a row to
// another tenant.
func (b *BelongsToTenant) Updating(ctx context.Context, values db.Values) error {
	id := tenant.ID(ctx)
	if id == "" {
		return nil
	}
	if b.TenantID != "" && b.TenantID != id {
		return ErrOtherTenant
	}
	if next, ok := values["tenant_id"]; ok && fmt.Sprint(next) != id {
		return ErrOtherTenant
	}

	return nil
}

// Deleting refuses to delete another tenant's row.
func (b *BelongsToTenant) Deleting(ctx context.Context) error {
	if id := tenant.ID(ctx); id != "" && b.TenantID != "" && b.TenantID != id {
		return ErrOtherTenant
	}

	return nil
}

// Query starts a query of model M limited to ctx's tenant. Outside a tenant
// it's model.Query[M]().
func Query[M any](ctx context.Context) *model.Builder[M] {
	return model.Query[M]().Scope(Scope[M](ctx))
}

// Scope returns a model scope that limits a query to ctx's tenant, for use
// with Builder.Scope.
func Scope[M any](ctx context.Context) func(q *model.Builder[M]) *model.Builder[M] {
	id := tenant.ID(ctx)

	return func(q *model.Builder[M]) *model.Builder[M] {
		if id == "" {
			return q
		}

		return q.WhereEq("tenant_id", id)
	}
}

// Find returns the model M with key in ctx's tenant. A row of another
// tenant is a not-found error.
func Find[M any](ctx context.Context, key any) (M, error) {
	return Query[M](ctx).WhereEq("id", key).First(ctx)
}

var identifier = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// ScopeThrough returns a model scope for single-database models that don't
// have a tenant_id column of their own but belong to a parent that does,
// such as comments of a tenant's posts:
//
//	comments, err := model.Query[models.Comment]().
//		Scope(singledb.ScopeThrough[models.Comment](r, "post_id", "posts")).
//		Get(r)
func ScopeThrough[M any](ctx context.Context, foreignKey, parentTable string) func(q *model.Builder[M]) *model.Builder[M] {
	id := tenant.ID(ctx)
	if !identifier.MatchString(foreignKey) || !identifier.MatchString(parentTable) {
		panic(fmt.Sprintf("tenancy: ScopeThrough needs plain column and table names, not %q and %q", foreignKey, parentTable))
	}

	return func(q *model.Builder[M]) *model.Builder[M] {
		if id == "" {
			return q
		}

		return q.WhereRaw(foreignKey+" in (select id from "+parentTable+" where tenant_id = ?)", id)
	}
}

// Unique is model.Unique limited to ctx's tenant, so two tenants may use the
// same value, such as the same project name:
//
//	rule.Field(&f.Name, rule.Required, singledb.Unique[models.Project]())
func Unique[M any](column ...string) validation.Rule {
	return tenantRule[model.UniqueRule[M]]{rule: model.Unique[M](column...), where: func(r model.UniqueRule[M], id string) validation.Rule { return r.Where("tenant_id", id) }}
}

// Exists is model.Exists limited to ctx's tenant, so a form can't reference
// another tenant's row.
func Exists[M any](column ...string) validation.Rule {
	return tenantRule[model.ExistsRule[M]]{rule: model.Exists[M](column...), where: func(r model.ExistsRule[M], id string) validation.Rule { return r.Where("tenant_id", id) }}
}

type tenantRule[R validation.Rule] struct {
	rule  R
	where func(rule R, id string) validation.Rule
}

// Validate runs the rule, limited to ctx's tenant.
func (r tenantRule[R]) Validate(ctx context.Context, field validation.Field) error {
	if id := tenant.ID(ctx); id != "" {
		return r.where(r.rule, id).Validate(ctx, field)
	}

	return r.rule.Validate(ctx, field)
}
