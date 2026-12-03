package tenancy

import (
	"context"
	"time"

	"go.laravel.com/web"

	"github.com/yousefkadah/laravel-go-multitenancy/features"
	"github.com/yousefkadah/laravel-go-multitenancy/features/assets"
	"github.com/yousefkadah/laravel-go-multitenancy/features/impersonation"
	"github.com/yousefkadah/laravel-go-multitenancy/features/maintenance"
	"github.com/yousefkadah/laravel-go-multitenancy/features/pending"
	"github.com/yousefkadah/laravel-go-multitenancy/features/redirect"
	"github.com/yousefkadah/laravel-go-multitenancy/features/settings"
)

// The features of the features folder.
type (
	// Feature is an optional feature, listed in Config.Features. See
	// [features.Feature].
	Feature = features.Feature
	// Impersonation lets the central application sign in to a tenant as
	// one of its users. See [impersonation.Impersonation].
	Impersonation = impersonation.Impersonation
	// TenantAssets serves each tenant's files. See [assets.TenantAssets].
	TenantAssets = assets.TenantAssets
	// Maintenance is a tenant's maintenance mode. See [maintenance.Mode].
	Maintenance = maintenance.Mode
)

var _ features.Tenancy = (*Tenancy)(nil)

// ImpersonationURL creates a one-time token that signs userID in to the
// tenant with tenantID, and returns the URL on the tenant's domain that uses
// it. After signing in, the user lands on redirect (/ when empty). It needs
// the Impersonation feature.
func (t *Tenancy) ImpersonationURL(ctx context.Context, tenantID, userID, redirect string) (string, error) {
	return impersonation.URL(ctx, t, tenantID, userID, redirect)
}

// RedirectToTenant returns a redirect to path on the tenant's primary
// domain, such as after sign-up in the central application.
func RedirectToTenant(ctx context.Context, tn *Tenant, path string) *web.Response {
	return redirect.RedirectToTenant(ctx, tn, path)
}

// Asset returns the URL path of a file in the current tenant's storage, as
// the TenantAssets feature serves it.
func Asset(ctx context.Context, path string) string { return assets.Asset(ctx, path) }

// GlobalAsset returns the absolute URL of a file in the application's public
// directory, shared by every tenant.
func GlobalAsset(ctx context.Context, path string) string { return assets.GlobalAsset(ctx, path) }

// Setting returns the value of key in the current tenant's data, or fallback
// outside a tenant or when the tenant hasn't set it. Laravel Go's config
// isn't per request, so code that should follow a tenant setting, such as a
// mail from-address, reads it here:
//
//	from := tenancy.Setting(r, "mail_from_address", cfg.Mail.From.Address)
func Setting[T any](ctx context.Context, key string, fallback T) T {
	return settings.Get(ctx, key, fallback)
}

// MaintenanceOf returns the tenant's maintenance mode, if it's on.
func MaintenanceOf(tn *Tenant) (Maintenance, bool) { return maintenance.Of(tn) }

// Down puts the tenant in maintenance mode: its routes answer 503.
func (t *Tenancy) Down(ctx context.Context, tn *Tenant, mode Maintenance) error {
	return maintenance.Down(ctx, t, tn, mode)
}

// Up takes the tenant out of maintenance mode.
func (t *Tenancy) Up(ctx context.Context, tn *Tenant) error { return maintenance.Up(ctx, t, tn) }

// CreatePending creates count pending tenants: tenants whose database is
// created, migrated, and seeded ahead of time, so sign-up can claim one with
// [Tenancy.PullPending] instantly. All and Select leave them out.
func (t *Tenancy) CreatePending(ctx context.Context, count int) ([]*Tenant, error) {
	return pending.Create(ctx, t, count)
}

// Pending returns the pending tenants, oldest first.
func (t *Tenancy) Pending(ctx context.Context) ([]Tenant, error) { return pending.List(ctx, t) }

// PullPending claims the oldest pending tenant, gives it nt's data and
// domains, and returns it. With no pending tenant, it creates the tenant
// as Create does. A pulled tenant keeps the ID it was created with, so
// nt.ID must be empty.
func (t *Tenancy) PullPending(ctx context.Context, nt NewTenant) (*Tenant, error) {
	return pending.Pull(End(ctx), t, nt)
}

// ClearPending deletes the pending tenants created before olderThan ago
// (every pending tenant when olderThan is zero), with their databases, and
// returns how many it deleted.
func (t *Tenancy) ClearPending(ctx context.Context, olderThan time.Duration) (int, error) {
	return pending.Clear(ctx, t, olderThan)
}
