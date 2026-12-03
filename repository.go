package tenancy

import (
	"context"
	"errors"
	"maps"
	"slices"
	"time"

	"go.laravel.com/event"
	"go.laravel.com/queue"

	"github.com/yousefkadah/laravel-go-multitenancy/lifecycle"
	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// NewTenant describes a tenant to create with [Tenancy.Create].
type NewTenant struct {
	// ID is the tenant's ID, such as acme. When empty, Create generates one
	// with Config.IDGenerator (a UUIDv7 by default).
	ID string
	// Data holds custom attributes, and reserved tenancy_ keys such as
	// tenancy_db_name.
	Data map[string]any
	// Domains are the tenant's domains: full hostnames such as acme.com, or
	// subdomain labels such as acme.
	Domains []string
}

// Repository returns the repository that loads and saves tenants:
// Config.Repository, or the central tenants and domains tables.
func (t *Tenancy) Repository() tenant.Repository {
	t.mu.RLock()
	defer t.mu.RUnlock()

	return t.repo
}

// forget forgets every cached lookup of the tenant with id, after it or its
// domains changed.
func (t *Tenancy) forget(id string) {
	t.identification().Forget(id)
	if forgetter, ok := t.Repository().(tenant.Forgetter); ok {
		forgetter.Forget(id)
	}
}

// Find returns the tenant with id, with its domains.
func (t *Tenancy) Find(ctx context.Context, id string) (*Tenant, error) {
	return t.Repository().Find(ctx, id)
}

// FindByDomain returns the tenant that owns domain, a full hostname or a
// subdomain label as stored in the domains table.
func (t *Tenancy) FindByDomain(ctx context.Context, domain string) (*Tenant, error) {
	return t.Repository().FindByDomain(ctx, domain)
}

// All returns every tenant except pending ones, ordered by ID.
func (t *Tenancy) All(ctx context.Context) ([]Tenant, error) {
	return t.Select(ctx, nil)
}

// Select returns the tenants whose IDs are in ids, or every tenant except
// pending ones when ids is empty, ordered by ID. An ID that matches no
// tenant is an error.
func (t *Tenancy) Select(ctx context.Context, ids []string) ([]Tenant, error) {
	return t.Repository().Select(ctx, ids)
}

// Domains returns the domains of the tenant with id.
func (t *Tenancy) Domains(ctx context.Context, id string) ([]Domain, error) {
	return t.Repository().Domains(ctx, id)
}

// Create creates a tenant and its domains, then runs the lifecycle:
// create its database, migrate it, and seed it, as Config says. With
// Config.LifecycleMode set to lifecycle.Queued, it runs in a queued job
// instead.
func (t *Tenancy) Create(ctx context.Context, nt NewTenant) (*Tenant, error) {
	id := nt.ID
	if id == "" {
		generated, err := t.Config().IDGenerator.NewID(ctx)
		if err != nil {
			return nil, err
		}
		id = generated
	}
	if !tenant.ValidID(id) {
		return nil, &tenant.InvalidIDError{ID: id}
	}
	names, err := tenant.NormalizeDomains(nt.Domains)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	tn := &Tenant{ID: id, CreatedAt: now, UpdatedAt: now}
	if nt.Data != nil {
		tn.Data.V = maps.Clone(nt.Data)
	}
	cctx := tenant.Central(ctx)
	lc := t.lifecycle()
	if slices.Contains(lc.SetUp.Steps(), lifecycle.CreateDatabase) && tn.ManagesDatabase() {
		// Refuse before the tenant exists rather than after.
		if err := lc.Runner.RefuseExisting(cctx, tn); err != nil {
			return nil, err
		}
	}
	if err := event.Dispatch(cctx, TenantCreating{Tenant: tn}); err != nil {
		return nil, err
	}
	if err := t.Repository().Insert(cctx, tn, names); err != nil {
		return nil, err
	}
	t.forget(tn.ID)
	if err := event.Dispatch(cctx, TenantCreated{Tenant: tn}); err != nil {
		return tn, err
	}
	for _, domain := range tn.Domains {
		if err := event.Dispatch(cctx, DomainCreated{Tenant: tn, Domain: domain}); err != nil {
			return tn, err
		}
	}

	if lc.Mode == lifecycle.Queued {
		if len(lc.SetUp) > 0 {
			_, err = queue.Dispatch(cctx, lifecycle.SetUpTenantDatabase{TenantID: tn.ID})
		}

		return tn, err
	}

	return tn, lc.SetUp.Run(cctx, tn)
}

// Update saves the tenant's data.
func (t *Tenancy) Update(ctx context.Context, tn *Tenant) error {
	if err := t.Repository().Update(ctx, tn); err != nil {
		return err
	}
	t.forget(tn.ID)

	return event.Dispatch(tenant.Central(ctx), TenantUpdated{Tenant: tn})
}

// Delete deletes the tenant, its domains, and (unless Config.DeleteDatabase
// is off or the tenant has tenancy_create_database false) its database.
func (t *Tenancy) Delete(ctx context.Context, id string) error {
	tn, err := t.Find(ctx, id)
	if err != nil {
		return err
	}
	cctx := tenant.Central(End(ctx))
	if err := event.Dispatch(cctx, TenantDeleting{Tenant: tn}); err != nil {
		return err
	}
	lc := t.lifecycle()
	if lc.Mode == lifecycle.Sync {
		if err := lc.TearDown.Run(cctx, tn); err != nil {
			return err
		}
	}
	t.Databases().Forget(tn.ID)
	if err := lc.Runner.DeleteDomains(cctx, tn); err != nil {
		return err
	}
	if err := t.Repository().Delete(cctx, tn.ID); err != nil {
		return err
	}
	t.forget(tn.ID)
	if err := event.Dispatch(cctx, TenantDeleted{Tenant: tn}); err != nil {
		return err
	}
	if lc.Mode == lifecycle.Queued && len(lc.TearDown) > 0 {
		_, err = queue.Dispatch(cctx, lifecycle.DeleteTenantDatabase{Tenant: *tn})
	}

	return err
}

// AddDomain adds a domain to the tenant with id.
func (t *Tenancy) AddDomain(ctx context.Context, id, domain string) (Domain, error) {
	name, err := tenant.NormalizeDomain(domain)
	if err != nil {
		return Domain{}, err
	}
	tn, err := t.Find(ctx, id)
	if err != nil {
		return Domain{}, err
	}
	created, err := t.Repository().AddDomain(ctx, tn.ID, name)
	if err != nil {
		return Domain{}, err
	}
	t.forget(tn.ID)

	return created, event.Dispatch(tenant.Central(ctx), DomainCreated{Tenant: tn, Domain: created})
}

// RemoveDomain removes domain from whichever tenant has it.
func (t *Tenancy) RemoveDomain(ctx context.Context, domain string) error {
	name, err := tenant.NormalizeDomain(domain)
	if err != nil {
		return err
	}
	tn, err := t.FindByDomain(ctx, name)
	if err != nil {
		return err
	}
	var removed Domain
	for _, d := range tn.Domains {
		if d.Domain == name {
			removed = d
		}
	}
	if err := t.Repository().RemoveDomain(ctx, name); err != nil {
		return err
	}
	t.forget(tn.ID)

	return event.Dispatch(tenant.Central(ctx), DomainDeleted{Tenant: tn, Domain: removed})
}

// errNoApp is returned by features that need the application that Install
// attaches.
var errNoApp = errors.New("tenancy: this needs the application: install the package with tenancy.Install(options) instead of listing tenancy.New in Packages")
