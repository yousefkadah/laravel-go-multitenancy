// Package redirect sends users from the central application to a tenant's
// domain, such as after sign-up. It's the CrossDomainRedirect feature of
// other tenancy packages.
package redirect

import (
	"context"

	"go.laravel.com/web"

	"github.com/yousefkadah/laravel-go-multitenancy/features"
	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// RedirectToTenant returns a redirect to path on the tenant's primary domain,
// such as after sign-up in the central application. It's the
// CrossDomainRedirect feature of other tenancy packages.
func RedirectToTenant(ctx context.Context, t *tenant.Tenant, path string) *web.Response {
	location, err := features.TenancyOf(ctx).URL(ctx, t, path)
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(location)
}
