package bootstrapper

import (
	"context"

	"go.laravel.com/db"

	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// Connector opens tenant database connections, such as
// *database.Databases.
type Connector interface {
	Connection(ctx context.Context, t *tenant.Tenant) (*db.DB, error)
}

// DatabaseBootstrapper binds ctx to the tenant's database, so models, the
// query builder, raw db calls, and transactions all run there.
type DatabaseBootstrapper struct {
	Connections Connector
}

// Kind is database.
func (DatabaseBootstrapper) Kind() Kind { return Database }

// Bootstrap binds ctx to the tenant's connection.
func (b DatabaseBootstrapper) Bootstrap(ctx context.Context, t *tenant.Tenant) (context.Context, error) {
	conn, err := b.Connections.Connection(ctx, t)
	if err != nil {
		return ctx, err
	}

	return conn.Context(ctx), nil
}
