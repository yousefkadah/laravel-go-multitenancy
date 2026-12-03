// Package settings reads per-tenant settings from the tenant's data: the
// tenant config feature of other tenancy packages.
package settings

import (
	"context"
	"encoding/json"

	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// Get returns the value of key in the current tenant's data, or fallback
// outside a tenant or when the tenant hasn't set it. Laravel Go's config
// isn't per request, so code that should follow a tenant setting, such as a
// mail from-address, reads it here:
//
//	from := settings.Get(r, "mail_from_address", cfg.Mail.From.Address)
func Get[T any](ctx context.Context, key string, fallback T) T {
	tn, ok := tenant.Current(ctx)
	if !ok {
		return fallback
	}
	raw, ok := tn.Get(key)
	if !ok || raw == nil {
		return fallback
	}
	if value, ok := raw.(T); ok {
		return value
	}
	// JSON numbers decode as float64: convert through JSON for other types.
	encoded, err := json.Marshal(raw)
	if err != nil {
		return fallback
	}
	var value T
	if err := json.Unmarshal(encoded, &value); err != nil {
		return fallback
	}

	return value
}
