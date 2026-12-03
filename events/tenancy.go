package events

import "github.com/yousefkadah/laravel-go-multitenancy/tenant"

// InitializingTenancy is dispatched before a context starts running in a
// tenant.
type InitializingTenancy struct{ Tenant *tenant.Tenant }

// TenancyInitialized is dispatched after a context starts running in a
// tenant, with that context.
type TenancyInitialized struct{ Tenant *tenant.Tenant }

// EndingTenancy is dispatched before a context stops running in a tenant.
type EndingTenancy struct{ Tenant *tenant.Tenant }

// TenancyEnded is dispatched after a context stops running in a tenant.
type TenancyEnded struct{ Tenant *tenant.Tenant }
