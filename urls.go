package tenancy

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

// URL returns the absolute URL of path on the tenant's primary domain: its
// first domain, or its subdomain of the first central domain when that
// domain has no dot. Use it to link to a tenant from the central
// application, a queued job, or a command. Inside a tenant's request,
// Laravel's own urls.To and urls.Route already use the tenant's host.
func (t *Tenancy) URL(ctx context.Context, tn *Tenant, path string) (string, error) {
	host, err := t.PrimaryHost(ctx, tn)
	if err != nil {
		return "", err
	}
	scheme := "https"
	if t.appCfg != nil {
		if app, err := url.Parse(t.appCfg.App.URL); err == nil && app.Scheme != "" {
			scheme = app.Scheme
			if port := app.Port(); port != "" {
				host += ":" + port
			}
		}
	}

	return scheme + "://" + host + "/" + strings.TrimPrefix(path, "/"), nil
}

// PrimaryHost returns the host of the tenant's primary domain, as [Tenancy.URL]
// uses it.
func (t *Tenancy) PrimaryHost(ctx context.Context, tn *Tenant) (string, error) {
	domains := tn.Domains
	if len(domains) == 0 {
		var err error
		if domains, err = t.Domains(ctx, tn.ID); err != nil {
			return "", err
		}
	}
	if len(domains) == 0 {
		return "", fmt.Errorf("tenancy: tenant %s has no domain", tn.ID)
	}
	host := domains[0].Domain
	if !strings.Contains(host, ".") {
		if central := t.Config().CentralDomains; len(central) > 0 {
			host += "." + central[0]
		}
	}

	return host, nil
}
