package settings_test

import (
	"context"
	"testing"

	"github.com/yousefkadah/laravel-go-multitenancy/features/settings"
	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

func TestGetReadsTheCurrentTenantsData(t *testing.T) {
	ctx := context.Background()
	if got := settings.Get(ctx, "seats", 1); got != 1 {
		t.Fatalf("outside a tenant Get = %v", got)
	}
	acme := &tenant.Tenant{ID: "acme"}
	acme.Set("seats", float64(25)) // as JSON decodes numbers
	acme.Set("plan", "pro")
	ctx = tenant.WithCurrent(ctx, acme, nil)
	if got := settings.Get(ctx, "seats", 1); got != 25 {
		t.Errorf("seats = %v", got)
	}
	if got := settings.Get(ctx, "plan", "free"); got != "pro" {
		t.Errorf("plan = %v", got)
	}
	if got := settings.Get(ctx, "missing", "default"); got != "default" {
		t.Errorf("missing = %v", got)
	}
}
