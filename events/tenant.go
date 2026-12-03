package events

import "github.com/yousefkadah/laravel-go-multitenancy/tenant"

// TenantCreating is dispatched before a tenant is inserted.
type TenantCreating struct{ Tenant *tenant.Tenant }

// TenantCreated is dispatched after a tenant and its domains are inserted,
// before its database is set up.
type TenantCreated struct{ Tenant *tenant.Tenant }

// TenantUpdated is dispatched after a tenant's data is saved.
type TenantUpdated struct{ Tenant *tenant.Tenant }

// TenantDeleting is dispatched before a tenant is deleted.
type TenantDeleting struct{ Tenant *tenant.Tenant }

// TenantDeleted is dispatched after a tenant, its domains, and its database
// are deleted.
type TenantDeleted struct{ Tenant *tenant.Tenant }
