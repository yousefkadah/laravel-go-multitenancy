package tenancy

import "github.com/yousefkadah/laravel-go-multitenancy/migrations"

// CentralMigrations are the package's migrations of the central database:
// the tenants and domains tables. The package registers them, so the
// application's own migrate command runs them. See [migrations.Central].
var CentralMigrations = migrations.Central

// ImpersonationMigration creates the table of one-time impersonation tokens.
// The Impersonation feature registers it.
var ImpersonationMigration = migrations.ImpersonationTokens
