package tenant

import (
	"context"
	"strings"
	"sync"
	"time"
)

// CachedRepository is a [Repository] that remembers the tenants Find and
// FindByDomain return for TTL, in memory, so identifying a tenant doesn't
// query the central database on every request. Writes go to the
// repository it wraps and forget the tenant at once on this server; other
// servers see the change when their entries expire. It's the
// CachedTenantRepository of the Laravel Rust package:
//
//	cfg.Repository = tenant.Cached(tenant.DatabaseRepository{}, time.Minute)
type CachedRepository struct {
	Repository
	ttl time.Duration

	mu      sync.Mutex
	entries map[string]cachedTenant
}

type cachedTenant struct {
	tenant  *Tenant
	expires time.Time
}

var (
	_ Repository = (*CachedRepository)(nil)
	_ Forgetter  = (*CachedRepository)(nil)
)

// Cached wraps repo with a cache of ttl.
func Cached(repo Repository, ttl time.Duration) *CachedRepository {
	return &CachedRepository{Repository: repo, ttl: ttl, entries: map[string]cachedTenant{}}
}

func (c *CachedRepository) remember(key string, find func() (*Tenant, error)) (*Tenant, error) {
	c.mu.Lock()
	entry, ok := c.entries[key]
	c.mu.Unlock()
	if ok && time.Now().Before(entry.expires) {
		return entry.tenant, nil
	}
	t, err := find()
	if err == nil {
		c.mu.Lock()
		c.entries[key] = cachedTenant{tenant: t, expires: time.Now().Add(c.ttl)}
		c.mu.Unlock()
	}

	return t, err
}

// Find returns the tenant with id, from the cache when it can.
func (c *CachedRepository) Find(ctx context.Context, id string) (*Tenant, error) {
	return c.remember("id:"+id, func() (*Tenant, error) { return c.Repository.Find(ctx, id) })
}

// FindByDomain returns the tenant that owns domain, from the cache when it
// can.
func (c *CachedRepository) FindByDomain(ctx context.Context, domain string) (*Tenant, error) {
	domain = strings.ToLower(domain)

	return c.remember("domain:"+domain, func() (*Tenant, error) { return c.Repository.FindByDomain(ctx, domain) })
}

// Forget forgets every cached entry of the tenant with id.
func (c *CachedRepository) Forget(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for key, entry := range c.entries {
		if entry.tenant.ID == id {
			delete(c.entries, key)
		}
	}
}

// Update saves the tenant and forgets it.
func (c *CachedRepository) Update(ctx context.Context, t *Tenant) error {
	defer c.Forget(t.ID)

	return c.Repository.Update(ctx, t)
}

// Delete deletes the tenant and forgets it.
func (c *CachedRepository) Delete(ctx context.Context, id string) error {
	defer c.Forget(id)

	return c.Repository.Delete(ctx, id)
}

// AddDomain adds the domain and forgets the tenant.
func (c *CachedRepository) AddDomain(ctx context.Context, id, domain string) (Domain, error) {
	defer c.Forget(id)

	return c.Repository.AddDomain(ctx, id, domain)
}

// RemoveDomain removes the domain and forgets its entry.
func (c *CachedRepository) RemoveDomain(ctx context.Context, domain string) error {
	c.mu.Lock()
	delete(c.entries, "domain:"+strings.ToLower(domain))
	c.mu.Unlock()

	return c.Repository.RemoveDomain(ctx, domain)
}
