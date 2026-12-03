# Migrations & seeders

Tenant migrations and seeders are separate from the central ones. The
central `migrate` command never runs them.

```go
tenancy.Install(options, func(cfg *tenancy.Config) {
	cfg.TenantMigrations = tenant.All     // []db.Migration
	cfg.TenantSeeders = tenantseeders.All // []laravel.Seeder
	cfg.TenantRollbacks = tenant.Rollbacks
})
```

They run:

- when a tenant is created (`TENANCY_MIGRATE_DATABASE`, on by default, and
  `TENANCY_SEED_DATABASE`, off by default);
- with `tenants:migrate`, `tenants:migrate-fresh`, and `tenants:seed`;
- from code: `t.Migrate(ctx, tenant, fresh)`, `t.Seed(ctx, tenant, names...)`.

Each migration runs with the tenant's context, so `schema.Create(ctx, ...)`
and `db.Table(...)` inside it target the tenant's database.

```sh
go run . tenants:migrate                          # every tenant
go run . tenants:migrate --tenants=acme,globex --parallel=4
go run . tenants:migrate-fresh --seed
go run . tenants:seed --class=demo
```

## Rolling back

Laravel Go migrations run forward only. To roll tenant migrations back, give
each migration an undo function, keyed by migration name:

```go
var Rollbacks = map[string]func(ctx context.Context) error{
	"2026_12_03_000001_create_notes_table": func(ctx context.Context) error {
		return schema.Drop(ctx, "notes")
	},
}
```

`tenants:rollback [--step=N]` then undoes the last batch (or N batches) in
each tenant, newest first. If any migration in those batches has no undo
function, it undoes nothing and tells you which one is missing.
`tenants:migrate-fresh` always works.
