package tenant

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Domain is a row of the central domains table: a full hostname such as
// acme.com, or a bare subdomain label such as acme that is combined with a
// central domain.
type Domain struct {
	ID        int64     `json:"id"`
	Domain    string    `json:"domain"`
	TenantID  string    `json:"tenant_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName is the central table that holds domains.
func (Domain) TableName() string { return "domains" }

var validDomain = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)*$`)

// NormalizeDomain lowercases domain and checks that it's a hostname or a
// subdomain label.
func NormalizeDomain(domain string) (string, error) {
	domain = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(domain)), ".")
	if len(domain) > 253 || !validDomain.MatchString(domain) {
		return "", fmt.Errorf("tenancy: %q isn't a domain: use a hostname such as acme.com or a subdomain such as acme", domain)
	}

	return domain, nil
}

// NormalizeDomains normalizes each of domains.
func NormalizeDomains(domains []string) ([]string, error) {
	names := make([]string, 0, len(domains))
	for _, domain := range domains {
		name, err := NormalizeDomain(domain)
		if err != nil {
			return nil, err
		}
		names = append(names, name)
	}

	return names, nil
}
