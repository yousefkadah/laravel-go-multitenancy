package bootstrapper

import (
	"context"

	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// RedisBootstrapper turns on the tenant prefix of [RedisKey], for Redis keys
// of your own. Prefix is the pattern; %tenant% is replaced by the tenant's
// ID.
type RedisBootstrapper struct {
	Prefix string
}

// Kind is redis.
func (RedisBootstrapper) Kind() Kind { return Redis }

// Bootstrap stores the tenant's prefix.
func (b RedisBootstrapper) Bootstrap(ctx context.Context, t *tenant.Tenant) (context.Context, error) {
	return WithValue(ctx, Redis, replaceTenant(b.Prefix, t.ID)), nil
}

// RedisKey returns key with the tenant's prefix when the redis bootstrapper
// is on and ctx runs in a tenant:
//
//	err := redis.From(ctx).Set(ctx, tenancy.RedisKey(ctx, "counter"), 1, 0).Err()
func RedisKey(ctx context.Context, key string) string {
	prefix, _ := Value[string](ctx, Redis)

	return prefix + key
}
