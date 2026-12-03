package tenant

import "context"

// Repository loads and saves tenants and their domains. It's the
// TenantRepository of the Laravel Rust package. The default,
// [DatabaseRepository], uses the central tenants and domains tables; wrap
// it with [Cached], or set tenancy.Config.Repository to a store of your
// own. Embed DatabaseRepository in yours to inherit what you don't change.
//
// Repositories only persist: the tenancy package validates input,
// dispatches events, and runs the lifecycle around them.
type Repository interface {
	// Find returns the tenant with id, with its domains, or a
	// *NotFoundError.
	Find(ctx context.Context, id string) (*Tenant, error)
	// FindByDomain returns the tenant that owns domain, a full hostname or
	// a subdomain label as stored, with its domains, or a *NotFoundError.
	FindByDomain(ctx context.Context, domain string) (*Tenant, error)
	// Select returns the tenants whose IDs are in ids, or every tenant
	// except pending ones when ids is empty, ordered by ID. An ID that
	// matches no tenant is a *NotFoundError.
	Select(ctx context.Context, ids []string) ([]Tenant, error)
	// Pending returns the pending tenants, oldest first.
	Pending(ctx context.Context) ([]Tenant, error)
	// Domains returns the domains of the tenant with id.
	Domains(ctx context.Context, id string) ([]Domain, error)
	// Insert saves a new tenant and its domains, normalized, at once, and
	// fills t.Domains.
	Insert(ctx context.Context, t *Tenant, domains []string) error
	// Update saves the tenant's data, or returns a *NotFoundError.
	Update(ctx context.Context, t *Tenant) error
	// Delete deletes the tenant with id and its domains at once.
	Delete(ctx context.Context, id string) error
	// AddDomain adds a normalized domain to the tenant with id.
	AddDomain(ctx context.Context, id, domain string) (Domain, error)
	// RemoveDomain removes a normalized domain.
	RemoveDomain(ctx context.Context, domain string) error
	// ClaimPending atomically claims the oldest pending tenant: it removes
	// the pending mark, merges data into the tenant's data, adds domains,
	// and returns the tenant. It returns nil, nil when no tenant is
	// pending.
	ClaimPending(ctx context.Context, data map[string]any, domains []string) (*Tenant, error)
}

// Forgetter is a [Repository] (or resolver) that caches tenants. The
// package calls Forget after it changes a tenant or its domains.
type Forgetter interface {
	Forget(id string)
}
