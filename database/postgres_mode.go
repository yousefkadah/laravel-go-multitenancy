package database

import (
	"fmt"
	"strings"
)

// PostgresMode is how tenants share a PostgreSQL server
// (TENANCY_POSTGRES_MODE).
type PostgresMode string

const (
	// PostgresDatabase gives each tenant a database of its own. It's the
	// default.
	PostgresDatabase PostgresMode = "database"
	// PostgresSchema gives each tenant a schema of the template database,
	// selected with search_path on each of the tenant's connections.
	PostgresSchema PostgresMode = "schema"
)

// String returns the mode's name.
func (m PostgresMode) String() string { return string(m) }

// Valid reports whether m is database or schema.
func (m PostgresMode) Valid() bool { return m == PostgresDatabase || m == PostgresSchema }

// ParsePostgresMode returns the mode named s; empty is database.
func ParsePostgresMode(s string) (PostgresMode, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return PostgresDatabase, nil
	}
	if m := PostgresMode(s); m.Valid() {
		return m, nil
	}

	return "", fmt.Errorf("TENANCY_POSTGRES_MODE is %q: use database or schema", s)
}
