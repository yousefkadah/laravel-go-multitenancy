// Package tenancy adds automatic multi-tenancy to Laravel Go applications.
//
// Install it with one line in bootstrap/app.go and put your tenant routes in
// Config.TenantRoutes. From then on, every request to a tenant's domain runs
// in that tenant: models, the query builder, raw db calls, transactions,
// cache, queued jobs, and logs all use the tenant's database, cache prefix,
// and context, without passing a tenant around:
//
//	func Options() laravel.Options {
//		return tenancy.Install(laravel.Options{
//			Drivers:    []db.Driver{postgres.Driver},
//			Migrations: migrations.All,
//			// ...
//		}, func(cfg *tenancy.Config) {
//			cfg.TenantRoutes = routes.Tenant
//			cfg.TenantMigrations = migrations.Tenant
//		})
//	}
//
// This is a community package. It isn't affiliated with or endorsed by
// Laravel.
package tenancy
