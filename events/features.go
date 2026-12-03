package events

import "github.com/yousefkadah/laravel-go-multitenancy/tenant"

// TenantMaintenanceModeEnabled is dispatched after tenants:down.
type TenantMaintenanceModeEnabled struct{ Tenant *tenant.Tenant }

// TenantMaintenanceModeDisabled is dispatched after tenants:up.
type TenantMaintenanceModeDisabled struct{ Tenant *tenant.Tenant }

// PendingTenantCreated is dispatched after a pending tenant is created.
type PendingTenantCreated struct{ Tenant *tenant.Tenant }

// PendingTenantPulled is dispatched after a pending tenant is claimed.
type PendingTenantPulled struct{ Tenant *tenant.Tenant }
