package lifecycle

import (
	"fmt"
	"strings"
)

// Step names a step of a lifecycle pipeline. Steps of your own are any
// other name.
type Step string

// The built-in steps.
const (
	// CreateDatabase creates the tenant's database (TENANCY_CREATE_DATABASE).
	CreateDatabase Step = "create_database"
	// MigrateDatabase runs the tenant migrations (TENANCY_MIGRATE_DATABASE).
	MigrateDatabase Step = "migrate_database"
	// SeedDatabase runs the tenant seeders (TENANCY_SEED_DATABASE).
	SeedDatabase Step = "seed_database"
	// DeleteDatabase deletes the tenant's database (TENANCY_DELETE_DATABASE).
	DeleteDatabase Step = "delete_database"
	// DeleteDomains removes the tenant's domains before the tenant is
	// deleted.
	DeleteDomains Step = "delete_domains"
)

// Steps are the built-in steps.
var Steps = []Step{CreateDatabase, MigrateDatabase, SeedDatabase, DeleteDatabase, DeleteDomains}

// String returns the step's name.
func (s Step) String() string { return string(s) }

// Valid reports whether s is a built-in step.
func (s Step) Valid() bool {
	for _, step := range Steps {
		if s == step {
			return true
		}
	}

	return false
}

// ParseStep returns the built-in step named s.
func ParseStep(s string) (Step, error) {
	if step := Step(strings.ToLower(strings.TrimSpace(s))); step.Valid() {
		return step, nil
	}

	return "", fmt.Errorf("tenancy: %q isn't a lifecycle step: use create_database, migrate_database, seed_database, delete_database, or delete_domains", s)
}
