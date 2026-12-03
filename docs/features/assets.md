# Tenant assets & URLs

## Serving tenant files

`TenantAssets` serves each tenant's files from its directory on the default
disk, on the tenant's own domains:

```go
cfg.Features = append(cfg.Features, tenancy.TenantAssets{}) // Path: "/tenancy/assets", Disk: ""
```

```go
tenancy.Storage(r).Put(r, "logo.png", data)       // stored under the tenant's directory
src := tenancy.Asset(r, "logo.png")               // "/tenancy/assets/logo.png"
```

In templates, the `tenantAsset` function does the same. A tenant can't read
another tenant's files through the route, and paths can't leave the tenant's
directory. Files shared by every tenant stay in your public directory;
`tenancy.GlobalAsset(ctx, "app.css")` returns their absolute URL.

## URLs to a tenant

Inside a tenant request, Laravel Go's `urls.To` and `urls.Route` already use
the tenant's host. From the central application, a job, or a command:

```go
link, err := tenancy.From(ctx).URL(ctx, tenant, "/billing") // https://acme.example.com/billing
host, err := tenancy.From(ctx).PrimaryHost(ctx, tenant)
```

The primary domain is the tenant's first domain; a subdomain label such as
`acme` becomes `acme.<first central domain>`. The scheme and port come from
`APP_URL`.

## Redirecting across domains

```go
return tenancy.RedirectToTenant(r, tenant, "/welcome")
```

sends the browser from the central sign-up page to the tenant's domain.
