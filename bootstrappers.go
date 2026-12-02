package tenancy

import (
	"context"
	"slices"

	"go.laravel.com/log"
)

// Bootstrapper makes one part of the application tenant-aware when tenancy
// initializes. Bootstrap returns a copy of ctx scoped to tenant. Add your
// own with Config.ExtraBootstrappers:
//
//	type SearchPrefix struct{}
//
//	func (SearchPrefix) Name() string { return "search" }
//
//	func (SearchPrefix) Bootstrap(ctx context.Context, tenant *tenancy.Tenant) (context.Context, error) {
//		return search.WithPrefix(ctx, "tenant_"+tenant.ID+"_"), nil
//	}
type Bootstrapper interface {
	// Name identifies the bootstrapper, such as database.
	Name() string
	// Bootstrap returns a copy of ctx scoped to tenant.
	Bootstrap(ctx context.Context, tenant *Tenant) (context.Context, error)
}

// Reverter is a [Bootstrapper] that undoes its scope when tenancy ends.
type Reverter interface {
	Revert(ctx context.Context) context.Context
}

// builtInBootstrappers returns the bootstrappers cfg turns on, in a fixed
// order, followed by cfg.ExtraBootstrappers.
func builtInBootstrappers(cfg Config) []Bootstrapper {
	var boots []Bootstrapper
	for _, boot := range []Bootstrapper{databaseBootstrapper{}, cacheBootstrapper{}, filesystemBootstrapper{}, queueBootstrapper{}, redisBootstrapper{}} {
		if cfg.enabled(boot.Name()) {
			boots = append(boots, boot)
		}
	}

	return append(boots, cfg.ExtraBootstrappers...)
}

func (t *Tenancy) bootstrappers() []Bootstrapper {
	t.mu.RLock()
	defer t.mu.RUnlock()

	return slices.Clone(t.boots)
}

// databaseBootstrapper binds ctx to the tenant's database, so models, the
// query builder, raw db calls, and transactions all run there.
type databaseBootstrapper struct{}

func (databaseBootstrapper) Name() string { return "database" }

func (databaseBootstrapper) Bootstrap(ctx context.Context, tenant *Tenant) (context.Context, error) {
	conn, err := From(ctx).Connection(ctx, tenant)
	if err != nil {
		return ctx, err
	}

	return conn.Context(ctx), nil
}

// cacheBootstrapper turns on the tenant prefix of the package's cache store.
// The store reads the tenant from ctx, so the bootstrapper only marks ctx.
type cacheBootstrapper struct{}

func (cacheBootstrapper) Name() string { return "cache" }

func (cacheBootstrapper) Bootstrap(ctx context.Context, _ *Tenant) (context.Context, error) {
	return ctx, nil
}

// filesystemBootstrapper turns on tenant disks for [Storage] and [Disk].
type filesystemBootstrapper struct{}

func (filesystemBootstrapper) Name() string { return "filesystem" }

func (filesystemBootstrapper) Bootstrap(ctx context.Context, _ *Tenant) (context.Context, error) {
	return ctx, nil
}

// queueBootstrapper carries the tenant's ID into every job, listener, mail,
// and notification queued from ctx.
type queueBootstrapper struct{}

func (queueBootstrapper) Name() string { return "queue" }

func (queueBootstrapper) Bootstrap(ctx context.Context, tenant *Tenant) (context.Context, error) {
	return log.WithHidden(ctx, hiddenTenantKey, tenant.ID), nil
}

func (queueBootstrapper) Revert(ctx context.Context) context.Context {
	return log.WithoutHidden(ctx, hiddenTenantKey)
}

// redisBootstrapper turns on the tenant prefix of [RedisKey].
type redisBootstrapper struct{}

func (redisBootstrapper) Name() string { return "redis" }

func (redisBootstrapper) Bootstrap(ctx context.Context, _ *Tenant) (context.Context, error) {
	return ctx, nil
}

// RedisKey returns key with the tenant's prefix when the redis bootstrapper
// is on and ctx runs in a tenant, for Redis keys of your own:
//
//	err := redis.From(ctx).Set(ctx, tenancy.RedisKey(ctx, "counter"), 1, 0).Err()
func RedisKey(ctx context.Context, key string) string {
	if !scopedBy(ctx, "redis") {
		return key
	}

	return replaceTenant(From(ctx).Config().CachePrefix, ID(ctx)) + key
}
