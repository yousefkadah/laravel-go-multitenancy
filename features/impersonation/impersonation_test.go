package impersonation_test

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
