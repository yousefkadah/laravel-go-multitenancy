package tenancy

import (
	"context"

	"go.laravel.com/db"

	"github.com/yousefkadah/laravel-go-multitenancy/database"
)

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
