package identification

import (
	"go.laravel.com/web"

	"github.com/yousefkadah/laravel-go-multitenancy/bootstrapper"
	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// SessionTenantKey is the session value that records the tenant a session
// started in.
const SessionTenantKey = "tenancy_tenant_id"

// ScopeSessions ties a session to the tenant it started in. A session that
// another tenant started is invalidated (its data and sign-in dropped)
// instead of shared. That matters with path or request data
// identification, where tenants share a cookie domain. The package adds it
// to tenancy.Config.TenantRoutes; add it yourself to tenant routes you
// register with tenancy.Routes.
type ScopeSessions struct{}

// Handle claims or checks the session.
func (ScopeSessions) Handle(r *web.Request, next web.Next) *web.Response {
	t, ok := tenant.Current(r)
	if !ok || !r.HasSession() || !bootstrapper.Active(r, bootstrapper.Session) {
		return next(r)
	}
	session := r.Session()
	owner, _ := session.Get(SessionTenantKey).(string)
	switch {
	case owner == "":
		session.Put(SessionTenantKey, t.ID)
	case owner != t.ID:
		// Another tenant's session: start over rather than share it.
		session.Invalidate()
		session.Put(SessionTenantKey, t.ID)
	}

	return next(r)
}
