package bootstrapper

import (
	"context"
	"fmt"
	"sync"
	"time"

	"go.laravel.com/cache"

	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// StoreName is the name of the package's cache store.
const StoreName = "tenancy"

// CacheBootstrapper turns on the tenant prefix of the package's cache
// [Store], which the tenancy package makes the default store. Prefix is
// the pattern; %tenant% is replaced by the tenant's ID.
type CacheBootstrapper struct {
	Prefix string
}

// Kind is cache.
func (CacheBootstrapper) Kind() Kind { return Cache }

// Bootstrap stores the tenant's prefix.
func (b CacheBootstrapper) Bootstrap(ctx context.Context, t *tenant.Tenant) (context.Context, error) {
	return WithValue(ctx, Cache, replaceTenant(b.Prefix, t.ID)), nil
}

// NewStore returns the store that wraps the store named inner.
func NewStore(inner string) *Store {
	return &Store{inner: inner}
}

// Store is a cache.Store that puts the tenant's prefix before every
// key while a tenant is active, and otherwise passes keys through to the
// store it wraps.
//
// Flushing in a tenant only forgets that tenant's values: the store keeps a
// generation number per tenant in its keys, and a flush moves the tenant to
// the next generation. Values of earlier generations expire as usual.
type Store struct {
	inner string

	mu    sync.Mutex
	store cache.Store
}

var _ cache.PruningStore = (*Store)(nil)

// wrapped returns the store this store wraps, opening it on first use.
func (s *Store) wrapped(ctx context.Context) (store cache.Store, err error) {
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
func (s *Store) prefix(ctx context.Context, store cache.Store) (string, error) {
	prefix, ok := Value[string](ctx, Cache)
	if !ok {
		return "", nil
	}
	raw, err := store.Get(ctx, generationKey(tenant.ID(ctx)))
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
func (s *Store) key(ctx context.Context, key string) (cache.Store, string, error) {
	store, err := s.wrapped(ctx)
	if err != nil {
		return nil, "", err
	}
	prefix, err := s.prefix(ctx, store)

	return store, prefix + key, err
}

// Get is the wrapped store's Get, with the tenant's prefix.
func (s *Store) Get(ctx context.Context, key string) ([]byte, error) {
	store, key, err := s.key(ctx, key)
	if err != nil {
		return nil, err
	}

	return store.Get(ctx, key)
}

// Put is the wrapped store's Put, with the tenant's prefix.
func (s *Store) Put(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	store, key, err := s.key(ctx, key)
	if err != nil {
		return err
	}

	return store.Put(ctx, key, value, ttl)
}

// CompareAndSwap is the wrapped store's CompareAndSwap, with the tenant's prefix.
func (s *Store) CompareAndSwap(ctx context.Context, key string, old, value []byte, ttl time.Duration) (bool, error) {
	store, key, err := s.key(ctx, key)
	if err != nil {
		return false, err
	}

	return store.CompareAndSwap(ctx, key, old, value, ttl)
}

// Increment is the wrapped store's Increment, with the tenant's prefix.
func (s *Store) Increment(ctx context.Context, key string, by int64) (int64, bool, error) {
	store, key, err := s.key(ctx, key)
	if err != nil {
		return 0, false, err
	}

	return store.Increment(ctx, key, by)
}

// Forget is the wrapped store's Forget, with the tenant's prefix.
func (s *Store) Forget(ctx context.Context, key string) error {
	store, key, err := s.key(ctx, key)
	if err != nil {
		return err
	}

	return store.Forget(ctx, key)
}

// Flush forgets every value of ctx's tenant, or of the whole store outside
// a tenant.
func (s *Store) Flush(ctx context.Context) error {
	store, err := s.wrapped(ctx)
	if err != nil {
		return err
	}
	if !Active(ctx, Cache) {
		return store.Flush(ctx)
	}
	key := generationKey(tenant.ID(ctx))
	if _, ok, err := store.Increment(ctx, key, 1); err != nil || ok {
		return err
	}
	if added, err := store.CompareAndSwap(ctx, key, nil, []byte("1"), generationTTL); err != nil || added {
		return err
	}
	_, _, err = store.Increment(ctx, key, 1)

	return err
}

// AcquireLock is the wrapped store's AcquireLock, with the tenant's prefix.
func (s *Store) AcquireLock(ctx context.Context, name, owner string, ttl time.Duration) (bool, error) {
	store, name, err := s.key(ctx, name)
	if err != nil {
		return false, err
	}

	return store.AcquireLock(ctx, name, owner, ttl)
}

// ReleaseLock is the wrapped store's ReleaseLock, with the tenant's prefix.
func (s *Store) ReleaseLock(ctx context.Context, name, owner string) (bool, error) {
	store, name, err := s.key(ctx, name)
	if err != nil {
		return false, err
	}

	return store.ReleaseLock(ctx, name, owner)
}

// LockOwner is the wrapped store's LockOwner, with the tenant's prefix.
func (s *Store) LockOwner(ctx context.Context, name string) (string, error) {
	store, name, err := s.key(ctx, name)
	if err != nil {
		return "", err
	}

	return store.LockOwner(ctx, name)
}

// Prune prunes the wrapped store when it supports pruning.
func (s *Store) Prune(ctx context.Context) error {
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
	prefix, _ := Value[string](ctx, Cache)

	return prefix + key
}
