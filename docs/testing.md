# Testing

## Your application's tests

The `tenancytest` package works with `go.laravel.com/laraveltest`:

```go
import "github.com/yousefkadah/laravel-go-multitenancy/tenancytest"

func TestDashboard(t *testing.T) {
	client := tests.New(t)
	acme := tenancytest.Tenant(t, client, "acme", "acme.test")

	client.Get(tenancytest.URL(t, client, acme, "/dashboard")).AssertOK()

	ctx := tenancytest.Context(t, client, acme)
	count, err := db.Table("projects").Count(ctx) // acme's database
}
```

- `tenancytest.Tenant(t, client, id, domains...)` creates a tenant (running
  its lifecycle) and deletes it, with its database, when the test ends.
  `tenancytest.Create(t, client, tenancy.NewTenant{...})` takes data too.
- `tenancytest.Context(t, client, tenant)` is `client.Context()` inside the tenant.
- `tenancytest.URL(t, client, tenant, path)` is an absolute URL on the
  tenant's domain; laraveltest sends requests to any host.

Add the test domains' parent to `TENANCY_CENTRAL_DOMAINS` in your test
environment (for example `localhost,test`) when you use subdomain tenants.

::: tip SQLite and RefreshDatabase
With an in-memory SQLite test database, tenant database files go to
`database/` under the application's base path. Point `DATABASE_URL` at a file
in `t.TempDir()` to keep them out of your project, as the package's own tests
do.
:::

## The package's tests

The suite runs on SQLite without services, and proves isolation: two tenants
writing the same table, cache keys, files, and queued jobs.

```sh
go test ./...
```

Against database servers:

```sh
TENANCY_TEST_POSTGRES_URL='postgres://postgres:secret@127.0.0.1:5432/central?sslmode=disable' \
TENANCY_TEST_MYSQL_URL='mysql://root:secret@127.0.0.1:3306/central' \
go test ./...

# the whole suite with a server as the central database
TENANCY_TEST_DATABASE_URL='postgres://postgres:secret@127.0.0.1:5432/central?sslmode=disable' go test -p 1 ./...
```
