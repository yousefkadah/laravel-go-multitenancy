// Package maintenance puts single tenants in maintenance mode: their routes
// answer 503 while the rest of the application stays up (tenants:down and
// tenants:up).
package maintenance

import (
	"context"
	"net/http"
	"slices"
	"strconv"
	"time"

	"go.laravel.com/event"
	"go.laravel.com/web"

	"github.com/yousefkadah/laravel-go-multitenancy/tenant"

	"github.com/yousefkadah/laravel-go-multitenancy/events"
	"github.com/yousefkadah/laravel-go-multitenancy/features"
)

// Mode is a tenant's maintenance mode, stored in its data under
// tenancy_maintenance_mode by tenants:down.
type Mode struct {
	// Message is shown on the 503 page.
	Message string `json:"message,omitempty"`
	// Retry is sent as the Retry-After header, in seconds.
	Retry int `json:"retry,omitempty"`
	// Secret lets a request through when it's the first path segment or the
	// X-Tenancy-Bypass header, so the team can check the tenant.
	Secret string `json:"secret,omitempty"`
	// Allowed lists IP addresses that bypass maintenance mode.
	Allowed []string `json:"allowed,omitempty"`
	// Since is when maintenance mode started.
	Since time.Time `json:"since"`
}

// Of returns the tenant's maintenance mode, if it's on.
func Of(t *tenant.Tenant) (Mode, bool) {
	if _, ok := t.Get(tenant.DataMaintenance); !ok {
		return Mode{}, false
	}
	var data struct {
		Maintenance *Mode `json:"tenancy_maintenance_mode"`
	}
	if err := t.Decode(&data); err != nil || data.Maintenance == nil {
		return Mode{}, false
	}

	return *data.Maintenance, true
}

// Down puts the tenant in maintenance mode: its routes answer 503.
func Down(ctx context.Context, ts features.Tenancy, t *tenant.Tenant, mode Mode) error {
	if mode.Since.IsZero() {
		mode.Since = time.Now().UTC()
	}
	t.Set(tenant.DataMaintenance, mode)
	if err := ts.Update(ctx, t); err != nil {
		return err
	}

	return event.Dispatch(tenant.Central(ctx), events.TenantMaintenanceModeEnabled{Tenant: t})
}

// Up takes the tenant out of maintenance mode.
func Up(ctx context.Context, ts features.Tenancy, t *tenant.Tenant) error {
	t.Forget(tenant.DataMaintenance)
	if err := ts.Update(ctx, t); err != nil {
		return err
	}

	return event.Dispatch(tenant.Central(ctx), events.TenantMaintenanceModeDisabled{Tenant: t})
}

// Check returns the 503 response for a tenant in maintenance mode, or nil
// to let the request through. The tenancy package runs it after
// identifying each request's tenant.
func Check(r *web.Request, t *tenant.Tenant) *web.Response {
	mode, ok := Of(t)
	if !ok {
		return nil
	}
	if mode.Secret != "" && r.Header.Get("X-Tenancy-Bypass") == mode.Secret {
		return nil
	}
	if slices.Contains(mode.Allowed, r.IP()) {
		return nil
	}
	message := mode.Message
	if message == "" {
		message = "Service Unavailable"
	}
	res := web.Text(message).WithStatus(http.StatusServiceUnavailable)
	if mode.Retry > 0 {
		res = res.WithHeader("Retry-After", strconv.Itoa(mode.Retry))
	}

	return res
}
