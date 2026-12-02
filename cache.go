package tenancy

import (
	"context"
	"fmt"

	"sync"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/cache"
)

// cacheStoreName is the name of the package's cache store.
const cacheStoreName = "tenancy"

// installCache makes the package's store the application's default cache
// store, wrapping the store CACHE_STORE named, so every cache call in a
// tenant gets the tenant's prefix without the application changing
// anything.
func (t *Tenancy) installCache(app *laravel.Registrar) {
	cfg := app.Config()
	inner := cfg.Cache.Store
	if inner == "" || inner == cacheStoreName {
		return
	}
	app.CacheStore(cacheStoreName, &tenantStore{t: t, inner: inner})
	cfg.Cache.Store = cacheStoreName
}

// tenantStore is a cache.Store that puts the tenant's prefix before every
// key while a tenant is active, and otherwise passes keys through to the
// store it wraps.
//
// Flushing in a tenant only forgets that tenant's values: the store keeps a
// generation number per tenant in its keys, and a flush moves the tenant to
// the next generation. Values of earlier generations expire as usual.
type tenantStore struct {
	t     *Tenancy
	inner string

	mu    sync.Mutex
	store cache.Store
}

var _ cache.PruningStore = (*tenantStore)(nil)

// wrapped returns the store this store wraps, opening it on first use.
func (s *tenantStore) wrapped(ctx context.Context) (store cache.Store, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.store != nil {
		return s.store, nil
	}
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("tenancy: the cache store %s couldn't open: %v", s.inner, r)
		}
	}()
	s.store = cache.Named(ctx, s.inner).Store()

	return s.store, nil
}

// prefix returns the tenant's key prefix for ctx, or "" outside a tenant.
func (s *tenantStore) prefix(ctx context.Context, store cache.Store) (string, error) {
	if !scopedBy(ctx, "cache") {
		return "", nil
	}
	prefix := replaceTenant(s.t.Config().CachePrefix, ID(ctx))
	raw, err := store.Get(ctx, generationKey(ID(ctx)))
	if err != nil {
		return "", err
	}
	if len(raw) > 0 && string(raw) != "0" {
		prefix += "g" + string(raw) + "_"
	}

	return prefix, nil
}

func generationKey(tenant string) string { return "tenancy_generation_" + tenant }

// generationTTL is how long a tenant's cache generation is kept: longer
// than any value cached before the flush that started it.
const generationTTL = 10 * 365 * 24 * time.Hour

// key returns the store and the stored name of key for ctx.
func (s *tenantStore) key(ctx context.Context, key string) (cache.Store, string, error) {
	store, err := s.wrapped(ctx)
	if err != nil {
		return nil, "", err
	}
	prefix, err := s.prefix(ctx, store)

	return store, prefix + key, err
}

func (s *tenantStore) Get(ctx context.Context, key string) ([]byte, error) {
	store, key, err := s.key(ctx, key)
	if err != nil {
		return nil, err
	}

	return store.Get(ctx, key)
}

func (s *tenantStore) Put(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	store, key, err := s.key(ctx, key)
	if err != nil {
		return err
	}

	return store.Put(ctx, key, value, ttl)
}

func (s *tenantStore) CompareAndSwap(ctx context.Context, key string, old, value []byte, ttl time.Duration) (bool, error) {
	store, key, err := s.key(ctx, key)
	if err != nil {
		return false, err
	}

	return store.CompareAndSwap(ctx, key, old, value, ttl)
}

func (s *tenantStore) Increment(ctx context.Context, key string, by int64) (int64, bool, error) {
	store, key, err := s.key(ctx, key)
	if err != nil {
		return 0, false, err
	}

	return store.Increment(ctx, key, by)
}

func (s *tenantStore) Forget(ctx context.Context, key string) error {
	store, key, err := s.key(ctx, key)
	if err != nil {
		return err
	}

	return store.Forget(ctx, key)
}

// Flush forgets every value of ctx's tenant, or of the whole store outside
// a tenant.
func (s *tenantStore) Flush(ctx context.Context) error {
	store, err := s.wrapped(ctx)
	if err != nil {
		return err
	}
	if !scopedBy(ctx, "cache") {
		return store.Flush(ctx)
	}
	key := generationKey(ID(ctx))
	if _, ok, err := store.Increment(ctx, key, 1); err != nil || ok {
		return err
	}
	if added, err := store.CompareAndSwap(ctx, key, nil, []byte("1"), generationTTL); err != nil || added {
		return err
	}
	_, _, err = store.Increment(ctx, key, 1)

	return err
}

func (s *tenantStore) AcquireLock(ctx context.Context, name, owner string, ttl time.Duration) (bool, error) {
	store, name, err := s.key(ctx, name)
	if err != nil {
		return false, err
	}

	return store.AcquireLock(ctx, name, owner, ttl)
}

func (s *tenantStore) ReleaseLock(ctx context.Context, name, owner string) (bool, error) {
	store, name, err := s.key(ctx, name)
	if err != nil {
		return false, err
	}

	return store.ReleaseLock(ctx, name, owner)
}

func (s *tenantStore) LockOwner(ctx context.Context, name string) (string, error) {
	store, name, err := s.key(ctx, name)
	if err != nil {
		return "", err
	}

	return store.LockOwner(ctx, name)
}

// Prune prunes the wrapped store when it supports pruning.
func (s *tenantStore) Prune(ctx context.Context) error {
	store, err := s.wrapped(ctx)
	if err != nil {
		return err
	}
	if pruning, ok := store.(cache.PruningStore); ok {
		return pruning.Prune(ctx)
	}

	return nil
}

// CacheKey returns the key under which the package's store keeps key for
// ctx's tenant, without CACHE_PREFIX. It's for debugging and tests.
func CacheKey(ctx context.Context, key string) string {
	if !scopedBy(ctx, "cache") {
		return key
	}

	return replaceTenant(From(ctx).Config().CachePrefix, ID(ctx)) + key
}
