package identification

import (
	"net/http"
	"net/url"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/web"
)

// TrustHosts replaces Laravel's TrustHosts middleware when
// tenancy.Config.TrustTenantDomains is on (the default). Besides the hosts Laravel
// trusts (APP_URL's host and its subdomains, or Hosts when set), it trusts
// the central domains, their subdomains, and every domain in the domains
// table, so a tenant's custom domain works in production as soon as it's
// added. Like Laravel's, it checks nothing in the local and testing
// environments.
type TrustHosts struct {
	// Hosts are the patterns Laravel's TrustHosts had, such as
	// *.example.com.
	Hosts []string
}

// Handle refuses untrusted hosts outside local and testing.
func (m TrustHosts) Handle(r *web.Request, next web.Next) *web.Response {
	cfg := config.From(r)
	if cfg.App.Env == config.Local || cfg.App.Env == config.Testing {
		return next(r)
	}
	host := strings.ToLower(r.Hostname())
	if m.trustsStatically(host, cfg.App.URL) {
		return next(r)
	}
	s := From(r)
	for _, central := range s.CentralDomains {
		if host == central || strings.HasSuffix(host, "."+central) {
			return next(r)
		}
	}
	if _, err := s.ResolveHost(r, host); err == nil {
		return next(r)
	}

	return web.Abortf(http.StatusBadRequest, "The host `%s` isn't trusted.", host)
}

func (m TrustHosts) trustsStatically(host, appURL string) bool {
	if len(m.Hosts) == 0 {
		parsed, err := url.Parse(appURL)
		if err != nil {
			return false
		}
		app := strings.ToLower(parsed.Hostname())

		return app == "*" || host == app || strings.HasSuffix(host, "."+app)
	}
	for _, pattern := range m.Hosts {
		pattern = strings.ToLower(pattern)
		if parent, ok := strings.CutPrefix(pattern, "*."); ok {
			if strings.HasSuffix(host, "."+parent) {
				return true
			}
			continue
		}
		if pattern == "*" || pattern == host {
			return true
		}
	}

	return false
}
