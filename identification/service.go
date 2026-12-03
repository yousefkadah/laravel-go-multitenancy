package identification

import (
	"context"
	"fmt"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/web"

	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// Check runs after a request's tenant is identified and before tenancy
// initializes; a response stops the request, such as the 503 of a tenant
// in maintenance mode.
type Check func(r *web.Request, t *tenant.Tenant) *web.Response

// Service is identification for one application. The tenancy package
// builds it from tenancy.Config and registers it as a service, where the
// middleware find it.
type Service struct {
	// Resolvers are the resolvers by strategy.
	Resolvers Registry
	// Strategy identifies the tenants of tenancy.Config.TenantRoutes and
	// of Early.
	Strategy Strategy
	// CentralDomains are the hosts of the central application.
	CentralDomains []string
	// Initialize runs a context in a tenant: tenancy.Initialize.
	Initialize func(ctx context.Context, t *tenant.Tenant) (context.Context, error)
	// NotFound renders requests whose tenant couldn't be identified.
	NotFound TenantNotFoundHandler
	// Checks run after identifying, before initializing.
	Checks []Check
}

// From returns the Service of ctx's application.
func From(ctx context.Context) *Service {
	return laravel.ServicesOf[*Service](ctx)
}

// IsCentral reports whether host is one of the central domains.
func (s *Service) IsCentral(host string) bool {
	host = strings.ToLower(host)
	for _, d := range s.CentralDomains {
		if d == host {
			return true
		}
	}

	return false
}

// Resolver returns the resolver of strategy.
func (s *Service) Resolver(strategy Strategy) (Resolver, error) {
	resolver, ok := s.Resolvers[strategy]
	if !ok {
		return nil, fmt.Errorf("tenancy: no resolver is registered for the %q identification strategy: add one to Config.Resolvers", strategy)
	}

	return resolver, nil
}

// Identify returns the tenant of r by strategy.
func (s *Service) Identify(r *web.Request, strategy Strategy) (*tenant.Tenant, error) {
	resolver, err := s.Resolver(strategy)
	if err != nil {
		return nil, err
	}
	identifier, err := resolver.Identifier(r)
	if err != nil {
		return nil, &Error{Strategy: strategy, Err: err}
	}
	t, err := resolver.Resolve(r, identifier)
	if err != nil {
		return nil, &Error{Strategy: strategy, Identifier: identifier, Err: err}
	}

	return t, nil
}

// ResolveHost returns the tenant whose domain or subdomain host is.
func (s *Service) ResolveHost(ctx context.Context, host string) (*tenant.Tenant, error) {
	resolver, err := s.Resolver(DomainOrSubdomain)
	if err != nil {
		return nil, err
	}

	return resolver.Resolve(ctx, strings.ToLower(host))
}

// Forget forgets the cached lookups of the tenant with id.
func (s *Service) Forget(id string) {
	for _, resolver := range s.Resolvers {
		if forgetter, ok := resolver.(tenant.Forgetter); ok {
			forgetter.Forget(id)
		}
	}
}

// Handle runs next in the tenant that strategy identifies, or renders the
// NotFound response. It's what every identification middleware does.
func (s *Service) Handle(r *web.Request, next web.Next, strategy Strategy) *web.Response {
	if tenant.Initialized(r) {
		return next(r)
	}
	t, err := s.Identify(r, strategy)
	if err != nil {
		return s.NotFound.TenantNotFound(r, err)
	}
	for _, check := range s.Checks {
		if res := check(r, t); res != nil {
			return res
		}
	}
	ctx, err := s.Initialize(r, t)
	if err != nil {
		return web.Fail(err)
	}

	return next(r.WithContext(ctx))
}

// ByStrategy is the identification middleware of any strategy, including
// strategies of your own:
//
//	route.Middleware(identification.ByStrategy{Strategy: "api_key"})
type ByStrategy struct {
	Strategy Strategy
}

// Handle identifies the tenant by m.Strategy.
func (m ByStrategy) Handle(r *web.Request, next web.Next) *web.Response {
	return From(r).Handle(r, next, m.Strategy)
}

// Middleware returns the identification middleware of strategy: the named
// middleware of a built-in strategy, or ByStrategy.
func Middleware(strategy Strategy) web.Middleware {
	switch strategy {
	case Domain:
		return InitializeTenancyByDomain{}
	case Subdomain:
		return InitializeTenancyBySubdomain{}
	case DomainOrSubdomain:
		return InitializeTenancyByDomainOrSubdomain{}
	case Path:
		return InitializeTenancyByPath{}
	case RequestData:
		return InitializeTenancyByRequestData{}
	case Origin:
		return InitializeTenancyByOriginHeader{}
	}

	return ByStrategy{Strategy: strategy}
}

// Default identifies the tenant by the application's strategy
// (tenancy.Config.Identification), for routes that should identify tenants
// however the tenant routes do, such as the routes of features.
type Default struct{}

// Handle identifies the tenant by the configured strategy.
func (Default) Handle(r *web.Request, next web.Next) *web.Response {
	s := From(r)

	return s.Handle(r, next, s.Strategy)
}
