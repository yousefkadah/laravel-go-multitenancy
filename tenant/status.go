package tenant

import "fmt"

// Status is the state of a tenant, as tenants:list shows it.
type Status string

const (
	// Active is a tenant that serves requests.
	Active Status = "active"
	// Pending is a tenant created ahead of time that no one has claimed yet.
	Pending Status = "pending"
	// Maintenance is a tenant whose routes answer 503 (tenants:down).
	Maintenance Status = "maintenance"
)

// Statuses are the valid statuses.
var Statuses = []Status{Active, Pending, Maintenance}

// String returns the status's name.
func (s Status) String() string { return string(s) }

// Valid reports whether s is one of [Statuses].
func (s Status) Valid() bool {
	for _, status := range Statuses {
		if s == status {
			return true
		}
	}

	return false
}

// ParseStatus returns the status named s.
func ParseStatus(s string) (Status, error) {
	if status := Status(s); status.Valid() {
		return status, nil
	}

	return "", fmt.Errorf("tenancy: %q isn't a tenant status: use active, pending, or maintenance", s)
}
