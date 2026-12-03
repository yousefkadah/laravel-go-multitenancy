package tenancy_test

import (
	"strings"
	"testing"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	tenancy "github.com/yousefkadah/laravel-go-multitenancy"
	"github.com/yousefkadah/laravel-go-multitenancy/internal/testapp"
)

func TestImpersonationSignsInWithAOneTimeToken(t *testing.T) {
	a := testapp.New(t, testapp.Setup{Configure: func(cfg *tenancy.Config) {
		cfg.Features = append(cfg.Features, tenancy.Impersonation{Login: func(r *web.Request, userID string) error {
			r.Session().Put("user", userID)
			return nil
		}})
		cfg.TenantRoutes = func(route *routing.Router, cfg *config.Config) {
			testapp.TenantRoutes(route, cfg)
			route.Get("/whoami", func(r *web.Request) *web.Response {
				user, _ := r.Session().Get("user").(string)
				return web.Text("user " + user)
			})
		}
	}})
	a.Create("acme", "acme.test")
	a.Create("globex", "globex.test")

	link, err := a.Tenancy().ImpersonationURL(a.Context(), "acme", "42", "/whoami")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(link, "http://acme.test/tenancy/impersonate/") {
		t.Fatalf("the link is %s", link)
	}
	// The token works only on its own tenant's domain...
	a.NewBrowser().Get(strings.Replace(link, "acme.test", "globex.test", 1)).AssertForbidden()
	// ...and only once.
	link, _ = a.Tenancy().ImpersonationURL(a.Context(), "acme", "42", "/whoami")
	browser := a.NewBrowser()
	browser.Get(link).AssertOK().AssertSee("user 42")
	browser.Get(link).AssertForbidden()
}

func TestTenantAssetsServeEachTenantsOwnFiles(t *testing.T) {
	a := testapp.New(t, testapp.Setup{Configure: func(cfg *tenancy.Config) {
		cfg.Features = append(cfg.Features, tenancy.TenantAssets{})
	}})
	acme := a.In(a.Create("acme", "acme.test"))
	a.Create("globex", "globex.test")
	if err := tenancy.Storage(acme).Put(acme, "logo.txt", []byte("acme logo")); err != nil {
		t.Fatal(err)
	}

	a.Get("http://acme.test/tenancy/assets/logo.txt").AssertOK().AssertSee("acme logo")
	a.Get("http://globex.test/tenancy/assets/logo.txt").AssertNotFound()
	a.Get("http://acme.test/tenancy/assets/../../central.sqlite").AssertNotFound()
	if got := tenancy.Asset(acme, "logo.txt"); got != "/tenancy/assets/logo.txt" {
		t.Fatalf("Asset = %s", got)
	}
}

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
