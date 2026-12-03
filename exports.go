package tenancy

import (
	"context"

	"github.com/yousefkadah/laravel-go-multitenancy/database"
	"github.com/yousefkadah/laravel-go-multitenancy/events"
	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// The models of the tenant folder, so applications import one path.
type (
	// Tenant is a row of the central tenants table. See [tenant.Tenant].
	Tenant = tenant.Tenant
	// Domain is a row of the central domains table. See [tenant.Domain].
	Domain = tenant.Domain
	// NewTenant describes a tenant to create with [Tenancy.Create].
	NewTenant = tenant.NewTenant
	// TenantStatus is a tenant's status: active, pending, or maintenance.
	TenantStatus = tenant.Status
	// TenantRepository loads and saves tenants. See [tenant.Repository].
	TenantRepository = tenant.Repository
	// IDGenerator generates the IDs of new tenants. See [tenant.IDGenerator].
	IDGenerator = tenant.IDGenerator
	// NotFoundError is returned when no tenant matches. It renders as a 404.
	NotFoundError = tenant.NotFoundError
	// InvalidIDError is returned for a tenant ID that [ValidID] rejects.
	InvalidIDError = tenant.InvalidIDError
)

// Reserved data keys, shared with the Laravel Rust package. See the tenant
// folder for what each does.
const (
	DataDBName         = tenant.DataDBName
	DataDBConnection   = tenant.DataDBConnection
	DataDBUsername     = tenant.DataDBUsername
	DataDBPassword     = tenant.DataDBPassword
	DataDBHost         = tenant.DataDBHost
	DataDBURL          = tenant.DataDBURL
	DataCreateDatabase = tenant.DataCreateDatabase
	DataMaintenance    = tenant.DataMaintenance
	DataPending        = tenant.DataPending
)

// Errors usable with errors.Is. Their names are shared with the Laravel
// Rust package.
var (
	// ErrTenantNotFound matches every *NotFoundError.
	ErrTenantNotFound = tenant.ErrNotFound
	// ErrNotInitialized is returned by code that needs a tenant outside one.
	ErrNotInitialized = tenant.ErrNotInitialized
)

// ValidID reports whether id may be a tenant ID: letters, digits, dashes,
// and underscores.
func ValidID(id string) bool { return tenant.ValidID(id) }

// Current returns the tenant that ctx runs in.
func Current(ctx context.Context) (*Tenant, bool) { return tenant.Current(ctx) }

// MustCurrent returns the tenant that ctx runs in, or panics with
// [ErrNotInitialized]. Use it in code that only runs on tenant routes.
func MustCurrent(ctx context.Context) *Tenant { return tenant.MustCurrent(ctx) }

// ID returns the ID of the tenant that ctx runs in, or "".
func ID(ctx context.Context) string { return tenant.ID(ctx) }

// Initialized reports whether ctx runs in a tenant.
func Initialized(ctx context.Context) bool { return tenant.Initialized(ctx) }

// Central returns a copy of ctx that runs on the central database, such as
// to read a central table from a tenant request. The tenant stays
// identified: [Current] still returns it.
func Central(ctx context.Context) context.Context { return tenant.Central(ctx) }

// RunCentral runs fn on the central database. See [Central].
func RunCentral(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(Central(ctx))
}

// The tenant databases of the database folder.
type (
	// DatabaseManager creates, deletes, and connects to tenant databases of
	// one driver. See [database.Manager].
	DatabaseManager = database.Manager
	// DatabaseTarget describes one tenant's database. See [database.Target].
	DatabaseTarget = database.Target
	// DatabaseDriver is the kind of database server, such as postgres.
	DatabaseDriver = database.Driver
	// PostgresMode is database (a database per tenant) or schema.
	PostgresMode = database.PostgresMode
	// DatabaseExistsError is returned when a new tenant's database already
	// exists. See [database.AlreadyExistsError].
	DatabaseExistsError = database.AlreadyExistsError
)

// Database errors usable with errors.Is.
var (
	// ErrInvalidDatabaseName matches a database name that isn't a plain
	// identifier.
	ErrInvalidDatabaseName = database.ErrInvalidName
	// ErrDatabaseAlreadyExists matches every *DatabaseExistsError.
	ErrDatabaseAlreadyExists = database.ErrAlreadyExists
)

// The events of the events folder, so listeners import one path. Each is
// the same type as its events.X original.
type (
	TenantCreating                = events.TenantCreating
	TenantCreated                 = events.TenantCreated
	TenantUpdated                 = events.TenantUpdated
	TenantDeleting                = events.TenantDeleting
	TenantDeleted                 = events.TenantDeleted
	DomainCreated                 = events.DomainCreated
	DomainDeleted                 = events.DomainDeleted
	CreatingDatabase              = events.CreatingDatabase
	DatabaseCreated               = events.DatabaseCreated
	MigratingDatabase             = events.MigratingDatabase
	DatabaseMigrated              = events.DatabaseMigrated
	SeedingDatabase               = events.SeedingDatabase
	DatabaseSeeded                = events.DatabaseSeeded
	RollingBackDatabase           = events.RollingBackDatabase
	DatabaseRolledBack            = events.DatabaseRolledBack
	DeletingDatabase              = events.DeletingDatabase
	DatabaseDeleted               = events.DatabaseDeleted
	InitializingTenancy           = events.InitializingTenancy
	TenancyInitialized            = events.TenancyInitialized
	EndingTenancy                 = events.EndingTenancy
	TenancyEnded                  = events.TenancyEnded
	TenantMaintenanceModeEnabled  = events.TenantMaintenanceModeEnabled
	TenantMaintenanceModeDisabled = events.TenantMaintenanceModeDisabled
	PendingTenantCreated          = events.PendingTenantCreated
	PendingTenantPulled           = events.PendingTenantPulled
)
