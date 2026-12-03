# Single-database tenancy

Instead of a database per tenant, tenants can share tables, each row marked
with a `tenant_id`. Turn the database bootstrapper off so queries stay on the
central database:

```sh
TENANCY_BOOTSTRAPPERS=cache,filesystem,queue
```

## BelongsToTenant

Add a `tenant_id` column to every tenant-owned table, and embed
`tenancy.BelongsToTenant` in the model:

```go
type Project struct {
	ID int64 `json:"id"`
	tenancy.BelongsToTenant
	Name string `json:"name"`
}
```

Inside a tenant:

- **creating** fills `tenant_id` automatically;
- **updating** or **deleting** another tenant's row fails with
  `tenancy.ErrOtherTenant` (a 404, so it doesn't reveal that the row exists);
- changing `tenant_id` to another tenant fails the same way.

If the model has its own `Creating`, `Updating`, or `Deleting` hook, call the
embedded one from it: `p.BelongsToTenant.Creating(ctx)`.

## Reading

Laravel Go models have no global scopes, so reads go through a scoped query:

```go
projects, err := tenancy.Query[Project](r).Where("archived", "=", false).Get(r)
project, err := tenancy.Find[Project](r, id)     // another tenant's row: not found
q := model.Query[Project]().Scope(tenancy.Scope[Project](r))
```

Outside a tenant, `tenancy.Query` is `model.Query` and sees every row.

## Models that belong through a parent

For tables without their own `tenant_id`, scope through the parent:

```go
comments, err := model.Query[Comment]().
	Scope(tenancy.ScopeThrough[Comment](r, "post_id", "posts")).
	Get(r)
```

## Validation

`unique` and `exists` rules should only see the tenant's rows:

```go
rule.Field(&f.Name, rule.Required, tenancy.Unique[Project]("name"))
rule.Field(&f.ProjectID, rule.Required, tenancy.Exists[Project]("id"))
```

Two tenants may then both have a project named "Website", and a form can't
reference another tenant's project.
