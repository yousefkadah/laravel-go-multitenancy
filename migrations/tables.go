package migrations

import (
	"context"

	"go.laravel.com/schema"
)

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
	return schema.Create(ctx, ImpersonationTokensTable, func(table *schema.Blueprint) {
		table.String("token").Primary()
		table.String("tenant_id").Index()
		table.String("user_id")
		table.String("auth_guard").Nullable()
		table.String("redirect_url")
		table.Timestamp("created_at")
		table.Foreign("tenant_id").References("tenants", "id").CascadeOnDelete().CascadeOnUpdate()
	})
}
