# Quickstart

This builds a small app where companies sign up on the central site and get
their own workspace on a subdomain. The complete version is in
[`examples/saas`](https://github.com/yousefkadah/laravel-go-multitenancy/tree/main/examples/saas).

## 1. Tenant migrations

```go
// database/migrations/tenant/migrations.go
var All = []db.Migration{
	{Name: "2026_12_03_000001_create_notes_table", Run: func(ctx context.Context) error {
		return schema.Create(ctx, "notes", func(table *schema.Blueprint) {
			table.ID()
			table.Text("body")
			table.Timestamps()
		})
	}},
}
```

## 2. Tenant routes

```go
// routes/tenant.go
func Tenant(route *routing.Router, cfg *config.Config) {
	route.Get("/", func(r *web.Request) *web.Response {
		notes, err := db.Table("notes").Pluck[string](r, "body") // this tenant's database
		if err != nil {
			return web.Fail(err)
		}
		return web.JSON(notes)
	})
	route.Post("/notes", func(r *web.Request) *web.Response {
		if err := db.Table("notes").Insert(r, db.Values{"body": r.FormValue("body")}); err != nil {
			return web.Fail(err)
		}
		return web.Redirect("/")
	})
}
```

## 3. Central routes

```go
// routes/central.go
func Central(route *routing.Router, cfg *config.Config) {
	route.Post("/signup", func(r *web.Request) *web.Response {
		company := r.FormValue("company")
		acme, err := tenancy.From(r).Create(r, tenancy.NewTenant{
			ID:      company,
			Domains: []string{company}, // company.<central domain>
		})
		if err != nil {
			return web.Fail(err)
		}
		return tenancy.RedirectToTenant(r, acme, "/")
	})
}
```

## 4. Install

```go
return tenancy.Install(options, func(cfg *tenancy.Config) {
	cfg.CentralRoutes = routes.Central
	cfg.TenantRoutes = routes.Tenant
	cfg.TenantMigrations = tenant.All
})
```

## 5. Run it

```sh
go run . migrate
go run . serve
```

Post `company=acme` to `http://localhost:8000/signup`. The package creates the
tenant, creates its database, runs the notes migration in it, and redirects to
`http://acme.localhost:8000/`. Notes you add there live only in acme's
database.

Run queue workers with `tenants:queue-work` instead of `queue:work`, so queued
jobs run in the tenant that dispatched them:

```sh
go run . tenants:queue-work
```
