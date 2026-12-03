// Package migrations holds the package's central migrations. Their names
// and columns are shared with the Laravel Rust package, so both can use one
// central database.
package migrations

import (
	"go.laravel.com/db"
)

// Central are the migrations of the central database: the tenants and
// domains tables. The tenancy package registers them, so the application's
// own migrate command runs them.
var Central = []db.Migration{
	{Name: "2026_12_03_000001_create_tenants_table", Run: createTenantsTable},
	{Name: "2026_12_03_000002_create_domains_table", Run: createDomainsTable},
}

// ImpersonationTokens creates the table of one-time impersonation tokens.
// The impersonation feature registers it.
var ImpersonationTokens = db.Migration{
	Name: "2026_12_03_000003_create_tenant_user_impersonation_tokens_table",
	Run:  createImpersonationTokensTable,
}

// ImpersonationTokensTable is the table ImpersonationTokens creates.
const ImpersonationTokensTable = "tenant_user_impersonation_tokens"
