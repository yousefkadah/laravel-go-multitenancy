package identification

import (
	"context"
	"sync"
	"time"

	"go.laravel.com/web"

	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// CachedResolver is a [Resolver] that remembers the tenants another
// resolver finds, by identifier, for a TTL, so identifying a tenant
// doesn't query the central database on every request
// (TENANCY_RESOLVER_CACHE_TTL). The package forgets a tenant's entries on
// this server as soon as it changes the tenant or its domains; other
// servers see the change when their entries expire.
type CachedResolver struct {
	Resolver
	ttl time.Duration

	mu      sync.Mutex
	entries map[string]cachedTenant
}

type cachedTenant struct {
	tenant  *tenant.Tenant
	expires time.Time
}

var _ tenant.Forgetter = (*CachedResolver)(nil)

// Cached wraps resolver with a cache of ttl.
func Cached(resolver Resolver, ttl time.Duration) *CachedResolver {
	return &CachedResolver{Resolver: resolver, ttl: ttl, entries: map[string]cachedTenant{}}
}

// Identifier is the wrapped resolver's.
func (c *CachedResolver) Identifier(r *web.Request) (string, error) {
	return c.Resolver.Identifier(r)
}

// Resolve returns the tenant identifier names, from the cache when it can.
func (c *CachedResolver) Resolve(ctx context.Context, identifier string) (*tenant.Tenant, error) {
	c.mu.Lock()
	entry, ok := c.entries[identifier]
	c.mu.Unlock()
	if ok && time.Now().Before(entry.expires) {
		return entry.tenant, nil
	}
	t, err := c.Resolver.Resolve(ctx, identifier)
	if err == nil {
		c.mu.Lock()
		c.entries[identifier] = cachedTenant{tenant: t, expires: time.Now().Add(c.ttl)}
		c.mu.Unlock()
	}

	return t, err
}

// Forget forgets every entry of the tenant with id.
func (c *CachedResolver) Forget(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for key, entry := range c.entries {
		if entry.tenant.ID == id {
			delete(c.entries, key)
		}
	}
}
