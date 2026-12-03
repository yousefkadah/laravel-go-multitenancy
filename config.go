package tenancy

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/routing"

	"github.com/yousefkadah/laravel-go-multitenancy/bootstrapper"
	"github.com/yousefkadah/laravel-go-multitenancy/database"
	"github.com/yousefkadah/laravel-go-multitenancy/identification"
	"github.com/yousefkadah/laravel-go-multitenancy/lifecycle"
	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// Config is the package's settings. [New] reads every field that has an
// environment variable from the application's environment (the same .env
// Laravel reads), then runs each function passed to [New] so the application
// can change any field in code.
//
// The environment variable names and defaults are shared with the sibling
// package for Laravel Rust, so a Go service and a Rust service can share one
// central tenant registry.
type Config struct {
	// CentralDomains are the hosts your central application (landing page,
	// sign-up, admin) answers on. Tenancy is never initialized on these
	// hosts. TENANCY_CENTRAL_DOMAINS, comma separated; defaults to
	// localhost,127.0.0.1.
	CentralDomains []string

	// Bootstrappers are the built-in bootstrappers that run when tenancy
	// initializes, of database, cache, filesystem, queue, and redis; the
	// session, log, and url ones always run (see bootstrapper.AlwaysOn).
	// TENANCY_BOOTSTRAPPERS, comma separated; defaults to
	// database,cache,filesystem,queue. An unknown name fails at startup.
	Bootstrappers []bootstrapper.Kind
	// ExtraBootstrappers are bootstrappers of your own. One whose Kind is a
	// built-in kind replaces that built-in; the others run after the
	// built-in ones, in order.
	ExtraBootstrappers []bootstrapper.Bootstrapper

	// Database configures the tenant databases.
	Database DatabaseConfig

	// CachePrefix is put in front of every cache key while a tenant is
	// active. %tenant% is replaced by the tenant's ID. TENANCY_CACHE_PREFIX;
	// defaults to tenant_%tenant%_.
	CachePrefix string
	// FilesystemSuffix is the directory (or S3 key prefix) added under each
	// disk's root for a tenant. %tenant% is replaced by the tenant's ID.
	// TENANCY_FILESYSTEM_SUFFIX; defaults to tenant%tenant%.
	FilesystemSuffix string

	// Header is the request header that InitializeTenancyByRequestData
	// reads. TENANCY_HEADER; defaults to X-Tenant.
	Header string
	// QueryParameter is the query string parameter that
	// InitializeTenancyByRequestData reads when the header is missing.
	// TENANCY_QUERY_PARAMETER; defaults to tenant.
	QueryParameter string
	// PathParameter is the route parameter that InitializeTenancyByPath
	// reads, such as /{tenant}/dashboard. TENANCY_PATH_PARAMETER; defaults to
	// tenant.
	PathParameter string
	// ResolverCacheTTL caches domain → tenant lookups in memory, so a
	// request doesn't query the central database to identify its tenant.
	// Creating, updating, or deleting a tenant or domain through the package
	// forgets its entries at once in this process; other processes see the
	// change within the TTL. Zero turns caching off.
	// TENANCY_RESOLVER_CACHE_TTL in seconds; defaults to 0.
	ResolverCacheTTL time.Duration

	// CreateDatabase creates a tenant's database when the tenant is created.
	// TENANCY_CREATE_DATABASE; defaults to true.
	CreateDatabase bool
	// MigrateDatabase runs TenantMigrations after creating the database.
	// TENANCY_MIGRATE_DATABASE; defaults to true.
	MigrateDatabase bool
	// SeedDatabase runs TenantSeeders after migrating. TENANCY_SEED_DATABASE;
	// defaults to false.
	SeedDatabase bool
	// DeleteDatabase drops a tenant's database when the tenant is deleted.
	// TENANCY_DELETE_DATABASE; defaults to true.
	DeleteDatabase bool
	// LifecycleMode is when the set-up (create → migrate → seed) and
	// tear-down (delete) pipelines run: lifecycle.Sync, during the call that
	// creates or deletes the tenant, or lifecycle.Queued, in a queued job.
	// TENANCY_QUEUE_LIFECYCLE=true is Queued; defaults to Sync.
	LifecycleMode lifecycle.ExecutionMode
	// ExtraSetUpJobs run after the set-up pipeline's built-in steps, such
	// as a job that creates the tenant's billing customer. A job of a
	// built-in step replaces that step's job.
	ExtraSetUpJobs []lifecycle.Job
	// ExtraDeleteJobs run after the tear-down pipeline's built-in step. A
	// job of a built-in step replaces that step's job.
	ExtraDeleteJobs []lifecycle.Job

	// TenantMigrations are the migrations of each tenant's database. The
	// central migrate command never runs them; tenants:migrate and the
	// lifecycle pipeline do.
	TenantMigrations []db.Migration
	// TenantRollbacks undo tenant migrations, by migration name, for
	// tenants:rollback. Laravel Go migrations run forward only, so a
	// migration can be rolled back only when it has a function here.
	TenantRollbacks map[string]func(ctx context.Context) error
	// TenantSeeders are the seeders of each tenant's database, run by
	// tenants:seed and (with SeedDatabase) the lifecycle pipeline.
	TenantSeeders []laravel.Seeder

	// TenantRoutes are the application's tenant web routes. The package
	// registers them in the web group with tenant identification
	// (Identification), PreventAccessFromCentralDomains, and ScopeSessions
	// attached, so a handler never has to think about which tenant it
	// serves. With InitializeTenancyByPath, every path is prefixed with
	// /{tenant} (PathParameter) and central domains are allowed.
	TenantRoutes func(route *routing.Router, cfg *config.Config)
	// TenantAPIRoutes are the application's tenant API routes, registered in
	// the api group with the same middleware.
	TenantAPIRoutes func(route *routing.Router, cfg *config.Config)
	// CentralRoutes are the application's central web routes. The package
	// binds them to the first central domain, so a path that also exists in
	// TenantRoutes (such as /) reaches the central route on the central host
	// and the tenant route everywhere else.
	CentralRoutes func(route *routing.Router, cfg *config.Config)
	// Identification is the strategy that identifies the tenants of
	// TenantRoutes, TenantAPIRoutes, and EarlyIdentification, such as
	// tenancy.ByPath. Defaults to tenancy.ByDomainOrSubdomain.
	Identification identification.Strategy
	// Resolvers adds or replaces resolvers by strategy, such as a resolver
	// of your own for an "api_key" strategy. See [identification.Resolver].
	Resolvers map[identification.Strategy]identification.Resolver
	// EarlyIdentification identifies the tenant in the global middleware
	// stack, before sessions start, so the session, CSRF token, and every
	// route run in the tenant. Unknown hosts that aren't central domains get
	// a 404. Defaults to false.
	EarlyIdentification bool
	// TrustTenantDomains replaces Laravel's TrustHosts middleware with one
	// that also trusts every domain in the domains table, so custom tenant
	// domains work in production without listing them. Defaults to true.
	TrustTenantDomains bool

	// NotFound renders the response for a request whose tenant couldn't be
	// identified. Defaults to a 404 (identification.Fail).
	NotFound identification.TenantNotFoundHandler

	// Drivers are the database drivers tenant connections may use, such as
	// postgres.Driver. Install fills them from Options.Drivers.
	Drivers []db.Driver
	// MaxTenantConnections is how many tenant connection pools stay open at
	// once. The least recently used pool closes when another tenant needs
	// one. Defaults to 100.
	MaxTenantConnections int
	// ConnectionsPerTenant limits each tenant pool's open connections.
	// Defaults to 5.
	ConnectionsPerTenant int

	// Repository loads and saves tenants and domains. Defaults to
	// tenant.DatabaseRepository, the central tenants and domains tables.
	// Wrap it with tenant.Cached to cache lookups, or use your own.
	Repository tenant.Repository
	// IDGenerator generates the IDs of tenants created without one.
	// Defaults to tenant.UUIDv7.
	IDGenerator tenant.IDGenerator

	// Features turns on optional features, such as impersonation and tenant
	// assets. See [Feature].
	Features []Feature
	// PendingCount is how many pending tenants tenants:pending-create keeps
	// ready when it's given no --count. Defaults to 5.
	PendingCount int
}

// DatabaseConfig configures how tenant databases are named and created.
type DatabaseConfig struct {
	// Prefix is put before a tenant's ID in its database name.
	// TENANCY_DB_PREFIX; defaults to tenant.
	Prefix string
	// Suffix is put after a tenant's ID in its database name.
	// TENANCY_DB_SUFFIX; defaults to "" (".sqlite" on SQLite).
	Suffix string
	// TemplateConnection names the connection in
	// config.Database.Connections whose URL tenant databases copy, with the
	// database name replaced. TENANCY_DB_TEMPLATE_CONNECTION; empty means the
	// default connection.
	TemplateConnection string
	// PostgresMode is database (a database per tenant) or schema (a schema
	// per tenant in the central database, selected with search_path).
	// TENANCY_POSTGRES_MODE; defaults to database.
	PostgresMode database.PostgresMode
	// Managers replaces or adds database managers by driver (the URL
	// scheme), such as database.Postgres or a driver of your own. See
	// [database.Manager].
	Managers map[database.Driver]database.Manager

	suffixSet bool
}

// readConfig reads Config from env with the shared defaults. It returns an
// error for a setting that doesn't parse, so a typo fails at startup.
func readConfig(env *config.Env) (Config, error) {
	var errs []error
	cfg := Config{
		CentralDomains:   list(env.String("TENANCY_CENTRAL_DOMAINS", "localhost,127.0.0.1")),
		CachePrefix:      env.String("TENANCY_CACHE_PREFIX", "tenant_%tenant%_"),
		FilesystemSuffix: env.String("TENANCY_FILESYSTEM_SUFFIX", "tenant%tenant%"),
		Header:           env.String("TENANCY_HEADER", "X-Tenant"),
		QueryParameter:   env.String("TENANCY_QUERY_PARAMETER", "tenant"),
		PathParameter:    env.String("TENANCY_PATH_PARAMETER", "tenant"),
		ResolverCacheTTL: time.Duration(env.Int("TENANCY_RESOLVER_CACHE_TTL", 0)) * time.Second,
		CreateDatabase:   env.Bool("TENANCY_CREATE_DATABASE", true),
		MigrateDatabase:  env.Bool("TENANCY_MIGRATE_DATABASE", true),
		SeedDatabase:     env.Bool("TENANCY_SEED_DATABASE", false),
		DeleteDatabase:   env.Bool("TENANCY_DELETE_DATABASE", true),
		LifecycleMode:    lifecycle.ModeOf(env.Bool("TENANCY_QUEUE_LIFECYCLE", false)),

		TrustTenantDomains:   true,
		MaxTenantConnections: 100,
		ConnectionsPerTenant: 5,
		PendingCount:         5,
	}
	cfg.Database = DatabaseConfig{
		Prefix:             env.String("TENANCY_DB_PREFIX", "tenant"),
		TemplateConnection: env.String("TENANCY_DB_TEMPLATE_CONNECTION", ""),
	}
	kinds, err := bootstrapper.ParseKinds(env.String("TENANCY_BOOTSTRAPPERS", "database,cache,filesystem,queue"))
	errs = append(errs, err)
	cfg.Bootstrappers = kinds
	mode, err := database.ParsePostgresMode(env.String("TENANCY_POSTGRES_MODE", "database"))
	errs = append(errs, err)
	cfg.Database.PostgresMode = mode
	if suffix, ok := env.Lookup("TENANCY_DB_SUFFIX"); ok {
		cfg.Database.Suffix, cfg.Database.suffixSet = suffix, true
	}

	return cfg, errors.Join(errs...)
}

// list splits a comma separated setting, dropping blanks.
func list(value string) []string {
	var out []string
	for part := range strings.SplitSeq(value, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, strings.ToLower(part))
		}
	}

	return out
}

// enabled reports whether the built-in bootstrapper of kind is on.
func (c Config) enabled(kind bootstrapper.Kind) bool {
	return slices.Contains(c.Bootstrappers, kind) || slices.Contains(bootstrapper.AlwaysOn, kind)
}
