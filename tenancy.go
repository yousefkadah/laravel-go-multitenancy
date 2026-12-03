// Package tenancy adds automatic multi-tenancy to Laravel Go applications.
//
// Install it with one line in bootstrap/app.go and put your tenant routes in
// Config.TenantRoutes. From then on, every request to a tenant's domain runs
// in that tenant: models, the query builder, raw db calls, transactions,
// cache, queued jobs, and logs all use the tenant's database, cache prefix,
// and context, without passing a tenant around:
//
//	func Options() laravel.Options {
//		return tenancy.Install(laravel.Options{
//			Drivers:    []db.Driver{postgres.Driver},
//			Migrations: migrations.All,
//			// ...
//		}, func(cfg *tenancy.Config) {
//			cfg.TenantRoutes = routes.Tenant
//			cfg.TenantMigrations = migrations.Tenant
//		})
//	}
//
// This is a community package. It isn't affiliated with or endorsed by
// Laravel.
package tenancy

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/yousefkadah/laravel-go-multitenancy/database"
	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// Tenancy is the package. Install it with [Install] or list [New] in
// laravel.Options.Packages. It is also the service that code reaches with
// [From].
type Tenancy struct {
	configure []func(cfg *Config)

	mu       sync.RWMutex
	cfg      Config
	appCfg   *config.Config
	app      *laravel.App
	dbs      *database.Databases
	repo     tenant.Repository
	boots    []Bootstrapper
	resolved *resolverCache
	features []Feature

	impersonationPath string
	assetPath         string
}

// New returns the package. Each configure function changes the settings
// that the package read from the environment:
//
//	Packages: []laravel.Package{
//		tenancy.New(func(cfg *tenancy.Config) {
//			cfg.Drivers = []db.Driver{postgres.Driver}
//			cfg.TenantRoutes = routes.Tenant
//		}),
//	},
//
// [Install] does the same and also fills Drivers from Options.Drivers and
// lets tenants:run call other commands.
func New(configure ...func(cfg *Config)) *Tenancy {
	return &Tenancy{configure: configure}
}

// installed is the value Install adds to the application's services.
type installed struct{}

// Install returns options with the package installed: it adds the package
// to Packages, gives it Options.Drivers for tenant databases, and lets its
// commands reach the application, so tenants:run can run any command for
// each tenant. It's the one line most applications need:
//
//	return tenancy.Install(laravel.Options{ ... }, func(cfg *tenancy.Config) {
//		cfg.TenantRoutes = routes.Tenant
//	})
func Install(options laravel.Options, configure ...func(cfg *Config)) laravel.Options {
	drivers := slices.Clone(options.Drivers)
	t := New(slices.Concat([]func(cfg *Config){func(cfg *Config) {
		if len(cfg.Drivers) == 0 {
			cfg.Drivers = drivers
		}
	}}, configure)...)
	options.Packages = append(slices.Clone(options.Packages), t)

	services := options.Services
	options.Services = func(env *config.Env, app *laravel.App) any {
		t.attach(app)
		if services != nil {
			return services(env, app)
		}

		return installed{}
	}

	return options
}

// attach remembers the application, for commands that call other commands.
func (t *Tenancy) attach(app *laravel.App) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.app = app
}

// From returns the Tenancy that ctx's application installed. It panics if
// the application didn't install the package.
func From(ctx context.Context) *Tenancy {
	return laravel.ServicesOf[*Tenancy](ctx)
}

// Config returns the package's settings.
func (t *Tenancy) Config() Config {
	t.mu.RLock()
	defer t.mu.RUnlock()

	return t.cfg
}

// Register installs the package in an application.
func (t *Tenancy) Register(app *laravel.Registrar) error {
	cfg, err := readConfig(app.Env())
	if err != nil {
		return err
	}
	for _, change := range t.configure {
		change(&cfg)
	}
	if err := t.setUp(cfg, app.Config()); err != nil {
		return err
	}
	cfg = t.Config()

	app.Services(t)
	app.Migrations(CentralMigrations...)
	app.Commands(t.commands()...)
	app.Jobs(SetUpTenantDatabase{}, DeleteTenantDatabase{})
	app.ViewFuncs(viewFuncs)

	if cfg.enabled("cache") {
		t.installCache(app)
	}
	app.Middleware(func(m *laravel.Middleware) {
		if cfg.TrustTenantDomains {
			for i, mw := range m.Global {
				if trust, ok := mw.(middleware.TrustHosts); ok {
					m.Global[i] = TrustHosts{Hosts: trust.Hosts}
				}
			}
		}
		if cfg.EarlyIdentification {
			m.Global.Append(earlyIdentification{})
		}
	})
	t.registerRoutes(app, cfg)

	var errs []error
	for _, feature := range cfg.Features {
		if err := feature.Register(t, app); err != nil {
			errs = append(errs, fmt.Errorf("the feature %T: %w", feature, err))
		}
	}

	return errors.Join(errs...)
}

// setUp validates cfg and resets the package's state for a new application.
func (t *Tenancy) setUp(cfg Config, appCfg *config.Config) error {
	if cfg.Identification == nil {
		cfg.Identification = InitializeTenancyByDomainOrSubdomain{}
	}
	if cfg.Repository == nil {
		cfg.Repository = tenant.DatabaseRepository{}
	}
	if cfg.IDGenerator == nil {
		cfg.IDGenerator = tenant.UUIDv7{}
	}
	if cfg.OnFail == nil {
		cfg.OnFail = func(r *web.Request, err error) *web.Response { return web.Fail(err) }
	}
	if cfg.MaxTenantConnections < 1 {
		cfg.MaxTenantConnections = 100
	}
	if cfg.ConnectionsPerTenant < 1 {
		cfg.ConnectionsPerTenant = 5
	}
	if !cfg.Database.PostgresMode.Valid() {
		return fmt.Errorf("Config.Database.PostgresMode is %q: use database.PostgresDatabase or database.PostgresSchema", cfg.Database.PostgresMode)
	}

	var errs []error
	known := []string{"database", "cache", "filesystem", "queue", "redis"}
	for _, name := range cfg.Bootstrappers {
		if !slices.Contains(known, name) {
			errs = append(errs, fmt.Errorf("TENANCY_BOOTSTRAPPERS names %q, which isn't a bootstrapper: use %s", name, strings.Join(known, ", ")))
		}
	}
	if cfg.enabled("database") && len(cfg.Drivers) == 0 {
		errs = append(errs, errors.New("tenant databases need database drivers: install the package with tenancy.Install(options), which uses Options.Drivers, or set Config.Drivers"))
	}
	if err := errors.Join(errs...); err != nil {
		return err
	}

	dbs := database.New(database.Options{
		Prefix:               cfg.Database.Prefix,
		Suffix:               cfg.Database.Suffix,
		SuffixSet:            cfg.Database.suffixSet,
		TemplateConnection:   cfg.Database.TemplateConnection,
		Managers:             database.DefaultManagers(cfg.Database.PostgresMode).With(cfg.Database.Managers),
		Drivers:              cfg.Drivers,
		ConnectionsPerTenant: cfg.ConnectionsPerTenant,
		MaxPools:             cfg.MaxTenantConnections,
		App:                  appCfg,
	})

	t.mu.Lock()
	defer t.mu.Unlock()
	if t.dbs != nil {
		t.dbs.Close()
	}
	t.cfg = cfg
	t.appCfg = appCfg
	t.repo = cfg.Repository
	t.dbs = dbs
	t.resolved = newResolverCache()
	t.boots = builtInBootstrappers(cfg)
	t.features = cfg.Features

	return nil
}

// registerRoutes registers the application's tenant and central routes.
func (t *Tenancy) registerRoutes(app *laravel.Registrar, cfg Config) {
	if cfg.TenantRoutes != nil {
		app.Web(func(route *routing.Router, appCfg *config.Config) {
			cfg.TenantRoutes(tenantRouter(route, cfg).Middleware(ScopeSessions{}), appCfg)
		})
	}
	if cfg.TenantAPIRoutes != nil {
		app.API(func(route *routing.Router, appCfg *config.Config) {
			cfg.TenantAPIRoutes(tenantRouter(route, cfg), appCfg)
		})
	}
	if cfg.CentralRoutes != nil && len(cfg.CentralDomains) > 0 {
		app.Web(func(route *routing.Router, appCfg *config.Config) {
			cfg.CentralRoutes(route.Domain(cfg.CentralDomains[0]).Middleware(CentralDomainsOnly{}), appCfg)
		})
	}
}

// tenantRouter returns route with cfg's identification attached. Host-based
// identification also refuses central domains; path identification puts
// the tenant parameter in front of every path.
func tenantRouter(route *routing.Router, cfg Config) *routing.Router {
	switch cfg.Identification.(type) {
	case InitializeTenancyByPath, *InitializeTenancyByPath:
		return route.Prefix("/{" + cfg.PathParameter + "}").Middleware(cfg.Identification)
	case InitializeTenancyByRequestData, *InitializeTenancyByRequestData:
		return route.Middleware(cfg.Identification)
	default:
		return route.Middleware(cfg.Identification, PreventAccessFromCentralDomains{})
	}
}

// Routes returns a router whose routes identify their tenant with the
// identification middleware given (InitializeTenancyByDomainOrSubdomain when
// none is) and refuse central domains, for applications that register tenant
// routes in their own route files instead of Config.TenantRoutes:
//
//	func Web(route *routing.Router, cfg *config.Config) {
//		tenant := tenancy.Routes(route)
//		tenant.Get("/dashboard", dashboard.Show)
//	}
func Routes(route *routing.Router, identification ...web.Middleware) *routing.Router {
	if len(identification) == 0 {
		identification = []web.Middleware{InitializeTenancyByDomainOrSubdomain{}}
	}

	return route.Middleware(append(identification, PreventAccessFromCentralDomains{})...)
}

// CentralRoutes returns a router whose routes answer only on central
// domains.
func CentralRoutes(route *routing.Router) *routing.Router {
	return route.Middleware(CentralDomainsOnly{})
}

// application returns the application that Install attached, if any.
func (t *Tenancy) application() (*laravel.App, bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	return t.app, t.app != nil
}

// Databases returns the tenant databases: their names, managers, and
// connection pools.
func (t *Tenancy) Databases() *database.Databases {
	t.mu.RLock()
	defer t.mu.RUnlock()

	return t.dbs
}

// Target returns the description of the tenant's database and the manager
// that handles it.
func (t *Tenancy) Target(ctx context.Context, tn *Tenant) (*DatabaseTarget, DatabaseManager, error) {
	return t.Databases().Target(ctx, tn)
}

// Connection returns the connection pool of the tenant's database, opening
// it on first use. Pools are reused across requests and closed when the
// least recently used one has to make room (Config.MaxTenantConnections).
func (t *Tenancy) Connection(ctx context.Context, tn *Tenant) (*db.DB, error) {
	return t.Databases().Connection(ctx, tn)
}

// Close closes every tenant connection pool.
func (t *Tenancy) Close() {
	if dbs := t.Databases(); dbs != nil {
		dbs.Close()
	}
}
