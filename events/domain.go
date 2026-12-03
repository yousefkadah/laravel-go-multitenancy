package events

import "github.com/yousefkadah/laravel-go-multitenancy/tenant"

// DomainCreated is dispatched after a domain is added to a tenant.
type DomainCreated struct {
	Tenant *tenant.Tenant
	Domain tenant.Domain
}

// DomainDeleted is dispatched after a domain is removed from a tenant.
type DomainDeleted struct {
	Tenant *tenant.Tenant
	Domain tenant.Domain
}
