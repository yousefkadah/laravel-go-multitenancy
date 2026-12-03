package tenancy

import (
	"context"
	"slices"
	"sync"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"github.com/yousefkadah/laravel-go-multitenancy/bootstrapper"
	"github.com/yousefkadah/laravel-go-multitenancy/database"
	"github.com/yousefkadah/laravel-go-multitenancy/identification"
	"github.com/yousefkadah/laravel-go-multitenancy/lifecycle"
	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// Tenancy is the package. Install it with [Install] or list [New] in
// laravel.Options.Packages. It is also the service that code reaches with
// [From].
type Tenancy struct {
	configure []func(cfg *Config)

	mu     sync.RWMutex
	cfg    Config
	appCfg *config.Config
	app    *laravel.App
	dbs    *database.Databases
	repo   tenant.Repository
	boots  []bootstrapper.Bootstrapper
	ident  *identification.Service
	lc     *lifecycle.Service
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

// application returns the application that Install attached, if any.
func (t *Tenancy) application() (*laravel.App, bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	return t.app, t.app != nil
}

// identification returns the identification service.
func (t *Tenancy) identification() *identification.Service {
	t.mu.RLock()
	defer t.mu.RUnlock()

	return t.ident
}
