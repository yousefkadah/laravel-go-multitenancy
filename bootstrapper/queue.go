package bootstrapper

import (
	"context"
	"encoding/json"

	"go.laravel.com/log"

	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// HiddenTenantKey is the hidden log value that carries the tenant's ID into
// queued jobs. The Laravel Rust package uses the same name.
const HiddenTenantKey = "tenancy_tenant"

// QueueBootstrapper carries the tenant's ID into every job, listener,
// mail, notification, and workflow queued from ctx, as a hidden context
// value that travels in the job's payload.
type QueueBootstrapper struct{}

// Kind is queue.
func (QueueBootstrapper) Kind() Kind { return Queue }

// Bootstrap adds the tenant's ID to ctx's hidden values.
func (QueueBootstrapper) Bootstrap(ctx context.Context, t *tenant.Tenant) (context.Context, error) {
	return log.WithHidden(ctx, HiddenTenantKey, t.ID), nil
}

// Revert removes the tenant's ID.
func (QueueBootstrapper) Revert(ctx context.Context) context.Context {
	return log.WithoutHidden(ctx, HiddenTenantKey)
}

// QueuedTenant returns the ID of the tenant whose job ctx runs, as the
// queue carried it, or "".
func QueuedTenant(ctx context.Context) string {
	id, _ := log.Hidden[string](ctx, HiddenTenantKey)

	return id
}

// TenantOfPayload returns the ID of the tenant that dispatched the queued
// job with payload, or "" for a job dispatched outside tenants. It's for
// custom workers.
func TenantOfPayload(payload []byte) string {
	var p struct {
		Hidden map[string]json.RawMessage `json:"hidden_context"`
	}
	if json.Unmarshal(payload, &p) != nil {
		return ""
	}
	var id string
	if json.Unmarshal(p.Hidden[HiddenTenantKey], &id) != nil {
		return ""
	}

	return id
}
