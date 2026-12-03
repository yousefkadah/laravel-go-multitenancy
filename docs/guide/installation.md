# Installation

Requirements: Go 1.27 and `go.laravel.com` v0.1.

```sh
go get github.com/yousefkadah/laravel-go-multitenancy
```

## Wire it into the application

Wrap your options with `tenancy.Install`. To start, it needs nothing else:

```go
// bootstrap/app.go
func Options() laravel.Options {
	return tenancy.Install(laravel.Options{
		// ... your options, unchanged
	})
}
```

The package's commands are now available. Scaffold the tenant files:

```sh
go run . tenancy:install
```

`tenancy:install` creates two files and appends the `TENANCY_*` settings to
`.env.example`:

- `routes/tenant.go`, with an example tenant route;
- `database/migrations/tenant/migrations.go`, the list of tenant migrations.

It never overwrites existing files, and prints the next step: hand both to
`Install`:

```go
// bootstrap/app.go
import (
	tenancy "github.com/yousefkadah/laravel-go-multitenancy"

	"app/database/migrations/tenant"
	"app/routes"
)

func Options() laravel.Options {
	return tenancy.Install(laravel.Options{
		Routes:     laravel.Routes{Web: routes.Web, API: routes.API, Health: "/up"},
		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		// ... the rest of your options
	}, func(cfg *tenancy.Config) {
		cfg.TenantRoutes = routes.Tenant
		cfg.TenantMigrations = tenant.All
	})
}
```

`Install` registers the package, takes the database drivers from
`Options.Drivers`, and keeps the application handle that `tenants:run` needs.

## Create the central tables

The package registers its central migrations, so your usual command creates
the `tenants` and `domains` tables:

```sh
go run . migrate
```

## Set the central domains

Tell the package which hosts belong to your central application (landing page,
sign-up, admin). Tenancy never starts on them:

```sh
TENANCY_CENTRAL_DOMAINS=example.com,localhost
```

A tenant with the domain `acme` is then reachable at `acme.example.com` (and
`acme.localhost` in development). A tenant can also have full domains such as
`acme.com`.

Next: [Quickstart](/guide/quickstart).
