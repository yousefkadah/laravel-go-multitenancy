# Maintenance mode

Take one tenant offline while the rest keep running:

```sh
go run . tenants:down --tenants=acme --message="Back at 10:00" --retry=600 --secret=letmein
go run . tenants:up --tenants=acme
```

While a tenant is down, its routes answer `503 Service Unavailable` with the
message and a `Retry-After` header. Requests with the header
`X-Tenancy-Bypass: letmein`, or from an address in `--allow`, get through.

From code:

```go
err := t.Down(ctx, tenant, tenancy.Maintenance{Message: "Upgrading", Retry: 600})
err = t.Up(ctx, tenant)
mode, down := tenancy.MaintenanceOf(tenant)
```

Both dispatch `TenantMaintenanceModeEnabled` / `TenantMaintenanceModeDisabled`.
