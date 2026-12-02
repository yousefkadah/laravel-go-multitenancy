package tenancy

import (
	"context"
	"net/http"
	"slices"
	"strconv"
	"time"

	"go.laravel.com/event"
	"go.laravel.com/web"
)

// Maintenance is a tenant's maintenance mode, stored in its data under
// tenancy_maintenance_mode by tenants:down.
type Maintenance struct {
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

// MaintenanceOf returns the tenant's maintenance mode, if it's on.
func MaintenanceOf(tenant *Tenant) (Maintenance, bool) {
	if _, ok := tenant.Get(DataMaintenance); !ok {
		return Maintenance{}, false
	}
	var data struct {
		Maintenance *Maintenance `json:"tenancy_maintenance_mode"`
	}
	if err := tenant.Decode(&data); err != nil || data.Maintenance == nil {
		return Maintenance{}, false
	}

	return *data.Maintenance, true
}

// Down puts the tenant in maintenance mode: its routes answer 503.
func (t *Tenancy) Down(ctx context.Context, tenant *Tenant, mode Maintenance) error {
	if mode.Since.IsZero() {
		mode.Since = time.Now().UTC()
	}
	tenant.Set(DataMaintenance, mode)
	if err := t.Update(ctx, tenant); err != nil {
		return err
	}

	return event.Dispatch(centralCtx(ctx), TenantMaintenanceModeEnabled{Tenant: tenant})
}

// Up takes the tenant out of maintenance mode.
func (t *Tenancy) Up(ctx context.Context, tenant *Tenant) error {
	if tenant.Data.V != nil {
		delete(tenant.Data.V, DataMaintenance)
	}
	if err := t.Update(ctx, tenant); err != nil {
		return err
	}

	return event.Dispatch(centralCtx(ctx), TenantMaintenanceModeDisabled{Tenant: tenant})
}

// maintenanceResponse returns the 503 response for a tenant in maintenance
// mode, or nil to let the request through.
func maintenanceResponse(r *web.Request, tenant *Tenant) *web.Response {
	mode, ok := MaintenanceOf(tenant)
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
