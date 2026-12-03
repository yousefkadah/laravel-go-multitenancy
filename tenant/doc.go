// Package tenant holds the tenant and domain models, the current-tenant
// context, and the repository that loads and saves tenants.
//
// It's the leaf of the package: every other folder of
// github.com/yousefkadah/laravel-go-multitenancy depends on it, and it
// depends on none of them. Applications usually reach it through the root
// tenancy package, which re-exports its everyday names (tenancy.Tenant,
// tenancy.Current, tenancy.ID).
package tenant
