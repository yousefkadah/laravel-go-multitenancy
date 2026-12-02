package tenancy

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"go.laravel.com/web"
)

// resolverCache remembers domain → tenant lookups for
// Config.ResolverCacheTTL. Creating, updating, and deleting a tenant or a
// domain through the package forgets that tenant's entries on this server;
// other servers see the change once their entries expire.
type resolverCache struct {
	mu      sync.Mutex
	entries map[string]resolved
}

type resolved struct {
	tenant  *Tenant
	expires time.Time
}

func newResolverCache() *resolverCache {
	return &resolverCache{entries: map[string]resolved{}}
}

func (c *resolverCache) get(key string) (*Tenant, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.entries[key]
	if !ok || time.Now().After(entry.expires) {
		delete(c.entries, key)
		return nil, false
	}

	return entry.tenant, true
}

func (c *resolverCache) put(key string, tenant *Tenant, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[key] = resolved{tenant: tenant, expires: time.Now().Add(ttl)}
}

func (c *resolverCache) forgetTenant(id string) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for key, entry := range c.entries {
		if entry.tenant.ID == id {
			delete(c.entries, key)
		}
	}
}

// cached resolves key with find, through the resolver cache when it's on.
func (t *Tenancy) cached(key string, find func() (*Tenant, error)) (*Tenant, error) {
	ttl := t.Config().ResolverCacheTTL
	if ttl <= 0 {
		return find()
	}
	if tenant, ok := t.resolved.get(key); ok {
		return tenant, nil
	}
	tenant, err := find()
	if err == nil {
		t.resolved.put(key, tenant, ttl)
	}

	return tenant, err
}

// ResolveDomain returns the tenant whose domain is host.
func (t *Tenancy) ResolveDomain(ctx context.Context, host string) (*Tenant, error) {
	host = strings.ToLower(host)

	return t.cached("domain:"+host, func() (*Tenant, error) { return t.FindByDomain(ctx, host) })
}

// subdomain returns the label of host under a central domain, such as acme
// for acme.example.com.
func (t *Tenancy) subdomain(host string) (string, bool) {
	host = strings.ToLower(host)
	for _, central := range t.Config().CentralDomains {
		if label, ok := strings.CutSuffix(host, "."+central); ok && label != "" && !strings.Contains(label, ".") {
			return label, true
		}
	}

	return "", false
}

// ResolveSubdomain returns the tenant whose subdomain label starts host,
// such as acme for acme.example.com when example.com is a central domain.
func (t *Tenancy) ResolveSubdomain(ctx context.Context, host string) (*Tenant, error) {
	label, ok := t.subdomain(host)
	if !ok {
		return nil, &NotFoundError{By: "subdomain", Value: host}
	}

	return t.cached("subdomain:"+label, func() (*Tenant, error) { return t.FindByDomain(ctx, label) })
}

// ResolveDomainOrSubdomain resolves host as a subdomain of a central domain,
// or else as a full domain.
func (t *Tenancy) ResolveDomainOrSubdomain(ctx context.Context, host string) (*Tenant, error) {
	if _, ok := t.subdomain(host); ok {
		return t.ResolveSubdomain(ctx, host)
	}

	return t.ResolveDomain(ctx, host)
}

// ResolveID returns the tenant with id, for path and request data
// identification.
func (t *Tenancy) ResolveID(ctx context.Context, id string) (*Tenant, error) {
	if !ValidID(id) {
		return nil, &NotFoundError{By: "id", Value: id}
	}

	return t.cached("id:"+id, func() (*Tenant, error) { return t.Find(ctx, id) })
}

// identify runs next in the tenant that resolve finds, or renders
// Config.OnFail.
func identify(r *web.Request, next web.Next, resolve func(t *Tenancy) (*Tenant, error)) *web.Response {
	if Initialized(r) {
		return next(r)
	}
	t := From(r)
	tenant, err := resolve(t)
	if err != nil {
		return t.Config().OnFail(r, err)
	}
	if res := maintenanceResponse(r, tenant); res != nil {
		return res
	}
	ctx, err := t.Initialize(r, tenant)
	if err != nil {
		return web.Fail(err)
	}

	return next(r.WithContext(ctx))
}

// InitializeTenancyByDomain identifies the tenant by the request's full
// host, such as acme.com, in the domains table.
type InitializeTenancyByDomain struct{}

func (InitializeTenancyByDomain) Handle(r *web.Request, next web.Next) *web.Response {
	return identify(r, next, func(t *Tenancy) (*Tenant, error) { return t.ResolveDomain(r, r.Hostname()) })
}

// InitializeTenancyBySubdomain identifies the tenant by the label in front
// of a central domain, such as acme in acme.example.com.
type InitializeTenancyBySubdomain struct{}

func (InitializeTenancyBySubdomain) Handle(r *web.Request, next web.Next) *web.Response {
	return identify(r, next, func(t *Tenancy) (*Tenant, error) { return t.ResolveSubdomain(r, r.Hostname()) })
}

// InitializeTenancyByDomainOrSubdomain identifies the tenant by subdomain on
// hosts under a central domain, and by full domain on every other host. It's
// the default identification of Config.TenantRoutes.
type InitializeTenancyByDomainOrSubdomain struct{}

func (InitializeTenancyByDomainOrSubdomain) Handle(r *web.Request, next web.Next) *web.Response {
	return identify(r, next, func(t *Tenancy) (*Tenant, error) { return t.ResolveDomainOrSubdomain(r, r.Hostname()) })
}

// InitializeTenancyByPath identifies the tenant by its ID in a route
// parameter, Config.PathParameter, such as /{tenant}/dashboard.
type InitializeTenancyByPath struct{}

func (InitializeTenancyByPath) Handle(r *web.Request, next web.Next) *web.Response {
	return identify(r, next, func(t *Tenancy) (*Tenant, error) {
		return t.ResolveID(r, r.PathValue(t.Config().PathParameter))
	})
}

// InitializeTenancyByRequestData identifies the tenant by its ID in the
// Config.Header request header, or else in the Config.QueryParameter query
// parameter, such as for an API used by a single-page application.
type InitializeTenancyByRequestData struct{}

func (InitializeTenancyByRequestData) Handle(r *web.Request, next web.Next) *web.Response {
	return identify(r, next, func(t *Tenancy) (*Tenant, error) {
		cfg := t.Config()
		id := r.Header.Get(cfg.Header)
		if id == "" && cfg.QueryParameter != "" {
			id = r.URL.Query().Get(cfg.QueryParameter)
		}
		if id == "" {
			return nil, &NotFoundError{By: "request data", Value: ""}
		}

		return t.ResolveID(r, id)
	})
}

// InitializeTenancyByOriginHeader identifies the tenant by the host of the
// request's Origin header, such as for a single-page application on the
// tenant's domain that calls a shared API host.
type InitializeTenancyByOriginHeader struct{}

func (InitializeTenancyByOriginHeader) Handle(r *web.Request, next web.Next) *web.Response {
	return identify(r, next, func(t *Tenancy) (*Tenant, error) {
		origin, err := url.Parse(r.Header.Get("Origin"))
		if err != nil || origin.Hostname() == "" {
			return nil, &NotFoundError{By: "origin", Value: r.Header.Get("Origin")}
		}

		return t.ResolveDomainOrSubdomain(r, origin.Hostname())
	})
}

// PreventAccessFromCentralDomains answers 404 on central domains, so tenant
// routes never run centrally. Config.TenantRoutes include it.
type PreventAccessFromCentralDomains struct{}

func (PreventAccessFromCentralDomains) Handle(r *web.Request, next web.Next) *web.Response {
	cfg := From(r).Config()
	if cfg.isCentral(r.Hostname()) {
		return web.Abort(http.StatusNotFound)
	}

	return next(r)
}

// CentralDomainsOnly answers 404 on every host that isn't a central domain,
// so central routes never run on a tenant's domain. Config.CentralRoutes
// include it.
type CentralDomainsOnly struct{}

func (CentralDomainsOnly) Handle(r *web.Request, next web.Next) *web.Response {
	if !From(r).Config().isCentral(r.Hostname()) {
		return web.Abort(http.StatusNotFound)
	}

	return next(r)
}

// PreventAccessFromUnwantedDomains answers 404 on hosts that are neither a
// central domain nor a tenant's domain, such as a stale DNS record pointing
// at your servers.
type PreventAccessFromUnwantedDomains struct{}

func (PreventAccessFromUnwantedDomains) Handle(r *web.Request, next web.Next) *web.Response {
	t := From(r)
	host := r.Hostname()
	if t.Config().isCentral(host) || Initialized(r) {
		return next(r)
	}
	if _, err := t.ResolveDomainOrSubdomain(r, host); err != nil {
		return web.Abort(http.StatusNotFound)
	}

	return next(r)
}

// Universal makes a route work both centrally and for tenants: on a central
// domain it runs centrally, and anywhere else it identifies the tenant with
// Identification (by default, by domain or subdomain).
type Universal struct {
	Identification web.Middleware
}

func (u Universal) Handle(r *web.Request, next web.Next) *web.Response {
	if From(r).Config().isCentral(r.Hostname()) {
		return next(r)
	}
	identification := u.Identification
	if identification == nil {
		identification = InitializeTenancyByDomainOrSubdomain{}
	}

	return identification.Handle(r, next)
}

// earlyIdentification identifies the tenant in the global middleware for
// Config.EarlyIdentification.
type earlyIdentification struct{}

func (earlyIdentification) Handle(r *web.Request, next web.Next) *web.Response {
	t := From(r)
	if t.Config().isCentral(r.Hostname()) {
		return next(r)
	}
	identification := t.Config().Identification
	if identification == nil {
		identification = InitializeTenancyByDomainOrSubdomain{}
	}

	return identification.Handle(r, next)
}

// ScopeSessions ties a session to the tenant it started in. A session that
// another tenant started is invalidated (its data and sign-in dropped)
// instead of shared. That matters with path or request data
// identification, where tenants share a cookie domain. The package adds it
// to Config.TenantRoutes; add it yourself to tenant routes you register with
// Routes.
type ScopeSessions struct{}

const sessionTenantKey = "tenancy_tenant_id"

func (ScopeSessions) Handle(r *web.Request, next web.Next) *web.Response {
	tenant, ok := Current(r)
	if !ok || !r.HasSession() {
		return next(r)
	}
	session := r.Session()
	owner, _ := session.Get(sessionTenantKey).(string)
	switch {
	case owner == "":
		session.Put(sessionTenantKey, tenant.ID)
	case owner != tenant.ID:
		// Another tenant's session: start over rather than share it.
		session.Invalidate()
		session.Put(sessionTenantKey, tenant.ID)
	}

	return next(r)
}
