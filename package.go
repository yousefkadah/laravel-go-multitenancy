package tenancy

import (
	"errors"
	"fmt"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"github.com/yousefkadah/laravel-go-multitenancy/bootstrapper"
	"github.com/yousefkadah/laravel-go-multitenancy/database"
	"github.com/yousefkadah/laravel-go-multitenancy/features/maintenance"
	"github.com/yousefkadah/laravel-go-multitenancy/identification"
	"github.com/yousefkadah/laravel-go-multitenancy/lifecycle"
	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// Register installs the package in an application: it reads Config, builds
// the subpackages' services from it, and registers the central migrations,
// commands, jobs, cache store, middleware, routes, and features.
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
	app.Services(t.ident)
	app.Services(t.lc)
	app.Migrations(CentralMigrations...)
	app.Commands(t.commands()...)
	app.Jobs(lifecycle.SetUpTenantDatabase{}, lifecycle.DeleteTenantDatabase{})
	app.ViewFuncs(viewFuncs)

	if cfg.enabled(bootstrapper.Cache) {
		installCache(app)
	}
	app.Middleware(func(m *laravel.Middleware) {
		if cfg.TrustTenantDomains {
			for i, mw := range m.Global {
				if trust, ok := mw.(middleware.TrustHosts); ok {
					m.Global[i] = identification.TrustHosts{Hosts: trust.Hosts}
				}
			}
		}
		if cfg.EarlyIdentification {
			m.Global.Append(identification.Early{})
		}
	})
	t.registerRoutes(app, cfg)

	var errs []error
	for _, feature := range cfg.Features {
		if err := feature.Register(app); err != nil {
			errs = append(errs, fmt.Errorf("the feature %T: %w", feature, err))
		}
	}

	return errors.Join(errs...)
}

// setUp validates cfg and builds the package's services for a new
// application.
func (t *Tenancy) setUp(cfg Config, appCfg *config.Config) error {
	if cfg.Identification == "" {
		cfg.Identification = identification.DomainOrSubdomain
	}
	if cfg.Repository == nil {
		cfg.Repository = tenant.DatabaseRepository{}
	}
	if cfg.IDGenerator == nil {
		cfg.IDGenerator = tenant.UUIDv7{}
	}
	if cfg.NotFound == nil {
		cfg.NotFound = identification.Fail{}
	}
	if cfg.MaxTenantConnections < 1 {
		cfg.MaxTenantConnections = 100
	}
	if cfg.LifecycleMode == "" {
		cfg.LifecycleMode = lifecycle.Sync
	}
	if !cfg.LifecycleMode.Valid() {
		return fmt.Errorf("Config.LifecycleMode is %q: use lifecycle.Sync or lifecycle.Queued", cfg.LifecycleMode)
	}
	if cfg.ConnectionsPerTenant < 1 {
		cfg.ConnectionsPerTenant = 5
	}
	if !cfg.Database.PostgresMode.Valid() {
		return fmt.Errorf("Config.Database.PostgresMode is %q: use database.PostgresDatabase or database.PostgresSchema", cfg.Database.PostgresMode)
	}
	if cfg.enabled(bootstrapper.Database) && len(cfg.Drivers) == 0 {
		return errors.New("tenant databases need database drivers: install the package with tenancy.Install(options), which uses Options.Drivers, or set Config.Drivers")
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
	ident := &identification.Service{
		Resolvers:      resolvers(cfg),
		Strategy:       cfg.Identification,
		CentralDomains: cfg.CentralDomains,
		Initialize:     t.Initialize,
		NotFound:       cfg.NotFound,
		Checks:         []identification.Check{maintenance.Check},
	}
	if _, err := ident.Resolver(cfg.Identification); err != nil {
		return err
	}

	t.mu.Lock()
	defer t.mu.Unlock()
	if t.dbs != nil {
		t.dbs.Close()
	}
	t.cfg = cfg
	t.appCfg = appCfg
	t.repo = cfg.Repository
	t.dbs = dbs
	t.ident = ident
	t.boots = t.selectBootstrappers(cfg)
	t.lc = t.newLifecycle(cfg)

	return nil
}

// resolvers returns the built-in resolvers with cfg.Resolvers added, each
// cached for cfg.ResolverCacheTTL when it's set.
func resolvers(cfg Config) identification.Registry {
	registry := identification.DefaultResolvers(identification.Options{
		Tenants:        cfg.Repository,
		CentralDomains: cfg.CentralDomains,
		Header:         cfg.Header,
		QueryParameter: cfg.QueryParameter,
		PathParameter:  cfg.PathParameter,
	})
	for strategy, resolver := range cfg.Resolvers {
		registry[strategy] = resolver
	}
	if cfg.ResolverCacheTTL > 0 {
		for strategy, resolver := range registry {
			registry[strategy] = identification.Cached(resolver, cfg.ResolverCacheTTL)
		}
	}

	return registry
}

// registerRoutes registers the application's tenant and central routes.
func (t *Tenancy) registerRoutes(app *laravel.Registrar, cfg Config) {
	if cfg.TenantRoutes != nil {
		app.Web(func(route *routing.Router, appCfg *config.Config) {
			cfg.TenantRoutes(tenantRouter(route, cfg).Middleware(identification.ScopeSessions{}), appCfg)
		})
	}
	if cfg.TenantAPIRoutes != nil {
		app.API(func(route *routing.Router, appCfg *config.Config) {
			cfg.TenantAPIRoutes(tenantRouter(route, cfg), appCfg)
		})
	}
	if cfg.CentralRoutes != nil && len(cfg.CentralDomains) > 0 {
		app.Web(func(route *routing.Router, appCfg *config.Config) {
			cfg.CentralRoutes(route.Domain(cfg.CentralDomains[0]).Middleware(identification.CentralDomainsOnly{}), appCfg)
		})
	}
}

// tenantRouter returns route with cfg's identification attached. Host-based
// identification also refuses central domains; path identification puts
// the tenant parameter in front of every path.
func tenantRouter(route *routing.Router, cfg Config) *routing.Router {
	mw := identification.Middleware(cfg.Identification)
	switch {
	case cfg.Identification == identification.Path:
		return route.Prefix("/{" + cfg.PathParameter + "}").Middleware(mw)
	case cfg.Identification.HostBased():
		return route.Middleware(mw, identification.PreventAccessFromCentralDomains{})
	default:
		return route.Middleware(mw)
	}
}
