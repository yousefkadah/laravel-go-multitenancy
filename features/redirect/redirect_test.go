package redirect_test

import (
	"testing"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	tenancy "github.com/yousefkadah/laravel-go-multitenancy"
	"github.com/yousefkadah/laravel-go-multitenancy/internal/testapp"
)

func TestTenantURLsAndCrossDomainRedirects(t *testing.T) {
	a := testapp.New(t, testapp.Setup{Configure: func(cfg *tenancy.Config) {
		cfg.CentralRoutes = func(route *routing.Router, _ *config.Config) {
			route.Get("/go/{tenant}", func(r *web.Request) *web.Response {
				tenant, err := tenancy.From(r).Find(r, r.PathValue("tenant"))
				if err != nil {
					return web.Fail(err)
				}
				return tenancy.RedirectToTenant(r, tenant, "/notes")
			})
		}
	}})
	acme := a.Create("acme", "acme.test")
	globex := a.Create("globex", "globex")

	if got, _ := a.Tenancy().URL(a.Context(), acme, "/billing"); got != "http://acme.test/billing" {
		t.Fatalf("URL = %s", got)
	}
	if got, _ := a.Tenancy().URL(a.Context(), globex, "billing"); got != "http://globex.central.test/billing" {
		t.Fatalf("URL = %s", got)
	}
	a.WithoutRedirects().Get("http://central.test/go/acme").AssertRedirect("http://acme.test/notes")
	if got := tenancy.GlobalAsset(a.Context(), "/app.css"); got != "http://central.test/app.css" {
		t.Fatalf("GlobalAsset = %s", got)
	}
}
