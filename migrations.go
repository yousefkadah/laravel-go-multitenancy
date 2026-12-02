package tenancy

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// CentralMigrations are the package's migrations of the central database:
// the tenants and domains tables. The package registers them, so the
// application's own migrate command runs them. Their names and columns are
// shared with the Laravel Rust package.
var CentralMigrations = []db.Migration{
	{Name: "2026_12_03_000001_create_tenants_table", Run: createTenantsTable},
	{Name: "2026_12_03_000002_create_domains_table", Run: createDomainsTable},
}

// ImpersonationMigration creates the table of one-time impersonation tokens.
// The Impersonation feature registers it.
var ImpersonationMigration = db.Migration{
	Name: "2026_12_03_000003_create_tenant_user_impersonation_tokens_table",
	Run:  createImpersonationTokensTable,
}

func createTenantsTable(ctx context.Context) error {
	return schema.Create(ctx, "tenants", func(table *schema.Blueprint) {
		table.String("id").Primary()
		table.JSON("data").Nullable()
		table.Timestamps()
	})
}

func createDomainsTable(ctx context.Context) error {
	return schema.Create(ctx, "domains", func(table *schema.Blueprint) {
		table.ID()
		table.String("domain").Unique()
		table.String("tenant_id").Index()
		table.Timestamps()
		table.Foreign("tenant_id").References("tenants", "id").CascadeOnDelete().CascadeOnUpdate()
	})
}

func createImpersonationTokensTable(ctx context.Context) error {
	return schema.Create(ctx, "tenant_user_impersonation_tokens", func(table *schema.Blueprint) {
		table.String("token").Primary()
		table.String("tenant_id").Index()
		table.String("user_id")
		table.String("auth_guard").Nullable()
		table.String("redirect_url")
		table.Timestamp("created_at")
		table.Foreign("tenant_id").References("tenants", "id").CascadeOnDelete().CascadeOnUpdate()
	})
}
