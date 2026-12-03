# User impersonation

Support staff in the central application can sign in to a tenant as one of
its users, through a one-time link.

```go
tenancy.Install(options, func(cfg *tenancy.Config) {
	cfg.Features = append(cfg.Features, tenancy.Impersonation{
		Login: func(r *web.Request, userID string) error {
			user, err := model.Find[models.User](r, userID) // the tenant's users table
			if err != nil {
				return err
			}
			return auth.Login(r, &user, false)
		},
		// TTL: time.Minute, Path: "/tenancy/impersonate"
	})
})
```

The feature adds the `tenant_user_impersonation_tokens` table (run `migrate`)
and a `GET /tenancy/impersonate/{token}` tenant route.

From the central application:

```go
link, err := tenancy.From(r).ImpersonationURL(r, "acme", "42", "/dashboard")
if err != nil {
	return web.Fail(err)
}
return web.Redirect(link)
```

The link opens on the tenant's primary domain. The route checks that the
token belongs to that tenant and is younger than the TTL (60 seconds),
deletes it, calls `Login`, and redirects to `/dashboard`. A token works once.
