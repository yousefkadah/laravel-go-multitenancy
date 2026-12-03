# Resource syncing

Resource syncing keeps a central record and its copies in tenant databases
in step, such as one user who belongs to several tenants.

::: info Not yet available
This feature is on the [roadmap](/roadmap). Until then, write the copy in a
listener: listen for your central model's change and use
`tenancy.RunForEach` (or `tenancy.RunFor`) to update the tenant copies.
:::

```go
laravel.Listen(func(ctx context.Context, e events.UserUpdated) error {
	return tenancy.RunForEach(ctx, e.TenantIDs, func(ctx context.Context, _ *tenancy.Tenant) error {
		_, err := db.Table("users").Where("global_id", "=", e.User.GlobalID).
			Update(ctx, db.Values{"name": e.User.Name, "email": e.User.Email})
		return err
	})
})
```
