package tenancy

import (
	"context"
	"slices"

	laravel "go.laravel.com"

	"github.com/yousefkadah/laravel-go-multitenancy/bootstrapper"
)

// The bootstrappers of the bootstrapper folder.
type (
	// Bootstrapper makes one part of the application tenant-aware. See
	// [bootstrapper.Bootstrapper].
	Bootstrapper = bootstrapper.Bootstrapper
	// Reverter is a Bootstrapper that undoes its scope when tenancy ends.
	Reverter = bootstrapper.Reverter
	// BootstrapperKind names a bootstrapper, such as database.
	BootstrapperKind = bootstrapper.Kind
	// TenantDisk is a storage disk scoped to a tenant. See
	// [bootstrapper.TenantDisk].
	TenantDisk = bootstrapper.TenantDisk
)

// registry returns the built-in bootstrappers for cfg, with
// cfg.ExtraBootstrappers of a built-in kind replacing that built-in.
func (t *Tenancy) registry(cfg Config) bootstrapper.Registry {
	registry := bootstrapper.Registry{
		bootstrapper.Database:   bootstrapper.DatabaseBootstrapper{Connections: t.dbs},
		bootstrapper.Cache:      bootstrapper.CacheBootstrapper{Prefix: cfg.CachePrefix},
		bootstrapper.Filesystem: bootstrapper.FilesystemBootstrapper{Suffix: cfg.FilesystemSuffix},
		bootstrapper.Queue:      bootstrapper.QueueBootstrapper{},
		bootstrapper.Session:    bootstrapper.SessionBootstrapper{},
		bootstrapper.Redis:      bootstrapper.RedisBootstrapper{Prefix: cfg.CachePrefix},
		bootstrapper.Log:        bootstrapper.LogBootstrapper{},
		bootstrapper.URL:        bootstrapper.URLBootstrapper{Generate: t.URL},
	}
	for _, extra := range cfg.ExtraBootstrappers {
		if extra.Kind().Valid() {
			registry[extra.Kind()] = extra
		}
	}

	return registry
}

// selectBootstrappers returns the bootstrappers that run, in order: the
// built-in kinds cfg turns on, then the extra ones of kinds of their own.
func (t *Tenancy) selectBootstrappers(cfg Config) []bootstrapper.Bootstrapper {
	boots := t.registry(cfg).Select(cfg.Bootstrappers)
	for _, extra := range cfg.ExtraBootstrappers {
		if !extra.Kind().Valid() {
			boots = append(boots, extra)
		}
	}

	return boots
}

func (t *Tenancy) bootstrappers() []bootstrapper.Bootstrapper {
	t.mu.RLock()
	defer t.mu.RUnlock()

	return slices.Clone(t.boots)
}

// installCache makes the package's store the application's default cache
// store, wrapping the store CACHE_STORE named, so every cache call in a
// tenant gets the tenant's prefix without the application changing
// anything.
func installCache(app *laravel.Registrar) {
	cfg := app.Config()
	inner := cfg.Cache.Store
	if inner == "" || inner == bootstrapper.StoreName {
		return
	}
	app.CacheStore(bootstrapper.StoreName, bootstrapper.NewStore(inner))
	cfg.Cache.Store = bootstrapper.StoreName
}

// Storage returns the default disk, scoped to ctx's tenant: every path goes
// under the tenant's directory. Swapping storage.From(r) for
// tenancy.Storage(r) is the only change:
//
//	err := tenancy.Storage(r).Put(r, "avatars/1.png", png)
func Storage(ctx context.Context) *TenantDisk { return bootstrapper.Storage(ctx) }

// Disk returns the disk named name, scoped to ctx's tenant.
func Disk(ctx context.Context, name string) *TenantDisk { return bootstrapper.Disk(ctx, name) }

// CacheKey returns the key under which the package's store keeps key for
// ctx's tenant, without CACHE_PREFIX. It's for debugging and tests.
func CacheKey(ctx context.Context, key string) string { return bootstrapper.CacheKey(ctx, key) }

// RedisKey returns key with the tenant's prefix when the redis bootstrapper
// is on and ctx runs in a tenant, for Redis keys of your own:
//
//	err := redis.From(ctx).Set(ctx, tenancy.RedisKey(ctx, "counter"), 1, 0).Err()
func RedisKey(ctx context.Context, key string) string { return bootstrapper.RedisKey(ctx, key) }

// TenantOfPayload returns the ID of the tenant that dispatched the queued
// job with payload, or "" for a job dispatched outside tenants. It's for
// custom workers.
func TenantOfPayload(payload []byte) string { return bootstrapper.TenantOfPayload(payload) }

// TenantURL returns the absolute URL of path on the primary domain of the
// tenant ctx runs in, such as for a link in a queued job's mail. Inside a
// tenant's request, Laravel's own urls.To and urls.Route already use the
// tenant's host.
func TenantURL(ctx context.Context, path string) (string, error) {
	return bootstrapper.TenantURL(ctx, path)
}
