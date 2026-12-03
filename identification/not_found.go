package identification

import "go.laravel.com/web"

// TenantNotFoundHandler renders the response to a request whose tenant
// couldn't be identified. Set tenancy.Config.NotFound to customize it,
// such as to redirect to the central sign-up page.
type TenantNotFoundHandler interface {
	TenantNotFound(r *web.Request, err error) *web.Response
}

// NotFoundFunc is a function that is a [TenantNotFoundHandler]:
//
//	cfg.NotFound = identification.NotFoundFunc(func(r *web.Request, err error) *web.Response {
//		return web.Redirect("https://example.com/signup")
//	})
type NotFoundFunc func(r *web.Request, err error) *web.Response

// TenantNotFound calls f.
func (f NotFoundFunc) TenantNotFound(r *web.Request, err error) *web.Response { return f(r, err) }

// Fail is the default [TenantNotFoundHandler]: it renders err, a 404 for a
// missing tenant.
type Fail struct{}

// TenantNotFound renders err.
func (Fail) TenantNotFound(_ *web.Request, err error) *web.Response { return web.Fail(err) }
