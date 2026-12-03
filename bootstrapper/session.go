package bootstrapper

import (
	"context"

	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// SessionBootstrapper turns on the identification.ScopeSessions middleware
// for the tenant: a session that another tenant started is invalidated
// instead of shared. It always runs.
type SessionBootstrapper struct{}

// Kind is session.
func (SessionBootstrapper) Kind() Kind { return Session }

// Bootstrap marks ctx; ScopeSessions does the work, since sessions belong
// to requests.
func (SessionBootstrapper) Bootstrap(ctx context.Context, _ *tenant.Tenant) (context.Context, error) {
	return ctx, nil
}
