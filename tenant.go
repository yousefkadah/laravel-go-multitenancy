package tenancy

import (
	"context"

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
	// CachedTenantRepository caches another repository's lookups. Make one
	// with tenant.Cached. See [tenant.CachedRepository].
	CachedTenantRepository = tenant.CachedRepository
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
