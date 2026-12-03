package identification

import (
	"fmt"
	"strings"
)

// Strategy is how a request names its tenant. Strategies of your own are
// any other name, registered with a resolver in tenancy.Config.Resolvers.
type Strategy string

// The built-in strategies.
const (
	// Domain identifies the tenant by the request's full host, such as
	// acme.com.
	Domain Strategy = "domain"
	// Subdomain identifies the tenant by the label in front of a central
	// domain, such as acme in acme.example.com.
	Subdomain Strategy = "subdomain"
	// DomainOrSubdomain is Subdomain on hosts under a central domain and
	// Domain on every other host. It's the default.
	DomainOrSubdomain Strategy = "domain_or_subdomain"
	// Path identifies the tenant by its ID in a route parameter, such as
	// /{tenant}/dashboard.
	Path Strategy = "path"
	// RequestData identifies the tenant by its ID in a header (X-Tenant)
	// or, failing that, a query parameter (tenant).
	RequestData Strategy = "request_data"
	// Origin identifies the tenant by the host of the Origin header.
	Origin Strategy = "origin"
)

// Strategies are the built-in strategies.
var Strategies = []Strategy{Domain, Subdomain, DomainOrSubdomain, Path, RequestData, Origin}

// String returns the strategy's name.
func (s Strategy) String() string { return string(s) }

// Valid reports whether s is a built-in strategy.
func (s Strategy) Valid() bool {
	for _, strategy := range Strategies {
		if s == strategy {
			return true
		}
	}

	return false
}

// HostBased reports whether s identifies tenants by host, so tenant routes
// that use it refuse central domains.
func (s Strategy) HostBased() bool { return s != Path && s != RequestData }

// ParseStrategy returns the built-in strategy named s.
func ParseStrategy(s string) (Strategy, error) {
	if strategy := Strategy(strings.ToLower(strings.TrimSpace(s))); strategy.Valid() {
		return strategy, nil
	}

	return "", fmt.Errorf("tenancy: %q isn't an identification strategy: use domain, subdomain, domain_or_subdomain, path, request_data, or origin", s)
}
