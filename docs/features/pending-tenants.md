# Pending tenants

Creating a database and running migrations takes a moment. Keep a pool of
tenants ready ahead of time and sign-up becomes instant.

```sh
go run . tenants:pending-create --count=10      # top the pool up to 10
go run . tenants:pending-clear --older-than=72h
```

Schedule `tenants:pending-create` to keep the pool full. Pending tenants are
left out of `All`, `tenants:list`, and the per-tenant commands
(`tenants:list --pending` shows them).

At sign-up, claim one:

```go
tenant, err := tenancy.From(r).PullPending(r, tenancy.NewTenant{
	Data:    map[string]any{"name": "Acme"},
	Domains: []string{"acme"},
})
```

`PullPending` takes the oldest pending tenant, gives it the data and domains,
and dispatches `PendingTenantPulled`. A pulled tenant keeps the ID it was
created with. If the pool is empty, it creates a tenant as `Create` does.

From code: `t.CreatePending(ctx, n)`, `t.Pending(ctx)`,
`t.ClearPending(ctx, olderThan)`. The default count is `Config.PendingCount` (5).
