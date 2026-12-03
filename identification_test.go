package tenancy_test

import (
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	tenancy "github.com/yousefkadah/laravel-go-multitenancy"
	"github.com/yousefkadah/laravel-go-multitenancy/internal/testapp"
)

func TestTenantRoutesIdentifyByDomainAndSubdomain(t *testing.T) {
	a := testapp.New(t, testapp.Setup{})
	a.Create("acme", "acme.test")
	a.Create("globex", "globex")

	a.Get("http://acme.test/").AssertOK().AssertSee("tenant acme")
	a.Get("http://ACME.test/").AssertOK().AssertSee("tenant acme")
	a.Get("http://globex.central.test/").AssertOK().AssertSee("tenant globex")
	a.Get("http://globex.localhost/").AssertOK().AssertSee("tenant globex")
	a.Get("http://unknown.test/").AssertNotFound()
	a.Get("http://unknown.central.test/").AssertNotFound()
}

func TestCentralRoutesAnswerOnlyOnTheCentralDomain(t *testing.T) {
	a := testapp.New(t, testapp.Setup{})
	a.Create("acme", "acme.test")

	a.Get("http://central.test/").AssertOK().AssertSee("central")
	a.Get("http://central.test/signup").AssertOK().AssertSee("signup")
	a.Get("http://acme.test/signup").AssertNotFound()
	// A tenant route on a central domain is refused.
	a.Get("http://central.test/notes").AssertNotFound()
	a.Get("http://localhost/notes").AssertNotFound()
}

func TestPathIdentificationPrefixesTenantRoutes(t *testing.T) {
	a := testapp.New(t, testapp.Setup{Configure: func(cfg *tenancy.Config) {
		cfg.Identification = tenancy.InitializeTenancyByPath{}
		cfg.CentralRoutes = nil
	}})
	a.Create("acme")
	a.Create("globex")

	a.Get("http://localhost/acme/").AssertOK().AssertSee("tenant acme")
	a.Get("http://localhost/globex/notes").AssertOK()
	a.Get("http://localhost/nobody/notes").AssertNotFound()
	a.Get("http://localhost/acme..%2f/notes").AssertNotFound()
}

func TestRequestDataIdentificationReadsTheHeaderThenTheQuery(t *testing.T) {
	a := testapp.New(t, testapp.Setup{Configure: func(cfg *tenancy.Config) {
		cfg.Identification = tenancy.InitializeTenancyByRequestData{}
		cfg.TenantRoutes = nil
		cfg.CentralRoutes = nil
		cfg.TenantAPIRoutes = func(route *routing.Router, _ *config.Config) {
			route.Get("/whoami", func(r *web.Request) *web.Response {
				return web.JSON(map[string]string{"tenant": tenancy.ID(r)})
			})
		}
	}})
	a.Create("acme")
	a.Create("globex")

	a.WithHeader("X-Tenant", "acme").Get("http://localhost/api/whoami").AssertOK().AssertJSONPath("tenant", "acme")
	a.Get("http://localhost/api/whoami?tenant=globex").AssertOK().AssertJSONPath("tenant", "globex")
	a.Get("http://localhost/api/whoami").AssertNotFound()
	a.WithHeader("X-Tenant", "nobody").Get("http://localhost/api/whoami").AssertNotFound()
}

func TestOriginHeaderAndUniversalRoutes(t *testing.T) {
	a := testapp.New(t, testapp.Setup{Options: func(options *laravel.Options) {
		options.Routes.API = func(route *routing.Router, _ *config.Config) {
			route.Middleware(tenancy.InitializeTenancyByOriginHeader{}).Get("/spa", func(r *web.Request) *web.Response {
				return web.Text("spa " + tenancy.ID(r))
			})
			route.Middleware(tenancy.Universal{}).Get("/pricing", func(r *web.Request) *web.Response {
				if id := tenancy.ID(r); id != "" {
					return web.Text("pricing for " + id)
				}
				return web.Text("pricing for everyone")
			})
		}
	}})
	a.Create("acme", "acme.test")

	a.WithHeader("Origin", "https://acme.test").Get("http://api.central.test/api/spa").AssertOK().AssertSee("spa acme")
	a.WithHeader("Origin", "https://evil.test").Get("http://api.central.test/api/spa").AssertNotFound()
	a.Get("http://central.test/api/pricing").AssertOK().AssertSee("pricing for everyone")
	a.Get("http://acme.test/api/pricing").AssertOK().AssertSee("pricing for acme")
}

func TestPreventAccessFromUnwantedDomains(t *testing.T) {
	a := testapp.New(t, testapp.Setup{Options: func(options *laravel.Options) {
		options.Routes.API = func(route *routing.Router, _ *config.Config) {
			route.Middleware(tenancy.PreventAccessFromUnwantedDomains{}).Get("/ping", func(r *web.Request) *web.Response {
				return web.Text("pong")
			})
		}
	}})
	a.Create("acme", "acme.test")

	a.Get("http://acme.test/api/ping").AssertOK()
	a.Get("http://central.test/api/ping").AssertOK()
	a.Get("http://evil.test/api/ping").AssertNotFound()
}

func TestEarlyIdentificationRunsBeforeEveryRoute(t *testing.T) {
	a := testapp.New(t, testapp.Setup{
		Configure: func(cfg *tenancy.Config) { cfg.EarlyIdentification = true },
		Options: func(options *laravel.Options) {
			options.Routes.Web = func(route *routing.Router, _ *config.Config) {
				route.Get("/plain", func(r *web.Request) *web.Response {
					return web.Text("plain " + tenancy.ID(r))
				})
			}
		},
	})
	a.Create("acme", "acme.test")

	a.Get("http://acme.test/plain").AssertOK().AssertSee("plain acme")
	a.Get("http://central.test/plain").AssertOK().AssertSee("plain")
	a.Get("http://evil.test/plain").AssertNotFound()
}

func TestTheResolverCacheForgetsRemovedDomains(t *testing.T) {
	a := testapp.New(t, testapp.Setup{Env: map[string]string{"TENANCY_RESOLVER_CACHE_TTL": "3600"}})
	a.Create("acme", "acme.test", "acme.example")

	a.Get("http://acme.example/").AssertOK()
	if err := a.Tenancy().RemoveDomain(a.Context(), "acme.example"); err != nil {
		t.Fatal(err)
	}
	a.Get("http://acme.example/").AssertNotFound()
	a.Get("http://acme.test/").AssertOK()
	if _, err := a.Tenancy().AddDomain(a.Context(), "acme", "acme.example"); err != nil {
		t.Fatal(err)
	}
	a.Get("http://acme.example/").AssertOK()
}

func TestTrustHostsTrustsTenantDomainsInProduction(t *testing.T) {
	a := testapp.New(t, testapp.Setup{
		Env: map[string]string{"APP_ENV": "production", "APP_DEBUG": "false"},
		Options: func(options *laravel.Options) {
			options.Middleware = func(m *laravel.Middleware, _ *config.Config) {
				for _, mw := range m.Global {
					if _, ok := mw.(tenancy.TrustHosts); ok {
						return
					}
				}
			}
		},
	})
	a.Create("acme", "acme.test")

	a.Get("http://acme.test/").AssertOK()
	a.Get("http://central.test/").AssertOK()
	a.Get("http://evil.test/").AssertBadRequest()
}

func TestMaintenanceModeAnswers503(t *testing.T) {
	a := testapp.New(t, testapp.Setup{})
	a.Create("acme", "acme.test")
	a.Create("globex", "globex.test")

	a.Command(`tenants:down --tenants=acme --message="Back soon" --retry=60 --secret=letmein`).AssertSuccessful()
	a.Get("http://acme.test/").AssertServiceUnavailable().AssertSee("Back soon").AssertHeader("Retry-After", "60")
	a.WithHeader("X-Tenancy-Bypass", "letmein").Get("http://acme.test/").AssertOK()
	a.Get("http://globex.test/").AssertOK()
	a.Command("tenants:list").AssertSuccessful().AssertOutputContains("maintenance")

	a.Command("tenants:up --tenants=acme").AssertSuccessful()
	a.Get("http://acme.test/").AssertOK()
}
