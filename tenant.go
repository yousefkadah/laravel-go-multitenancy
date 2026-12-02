package tenancy

import (
	"encoding/json/v2"
	"fmt"
	"regexp"
	"time"

	"go.laravel.com/db"
)

// Tenant is a row of the central tenants table. Its ID is chosen by your
// application (such as acme) or generated as a UUIDv7 when empty. Data holds
// custom attributes as a JSON object; keys that start with tenancy_ are
// reserved for the package, such as tenancy_db_name.
//
// The tenants table is shared with the Laravel Rust package, so both can read
// the same registry.
type Tenant struct {
	ID        string                  `json:"id"`
	Data      db.JSON[map[string]any] `json:"data"`
	CreatedAt time.Time               `json:"created_at"`
	UpdatedAt time.Time               `json:"updated_at"`

	// Domains are the tenant's domains when loaded with [Tenancy.Find] and
	// friends. They aren't a column.
	Domains []Domain `json:"domains,omitempty" db:"-"`
}

// TableName is the central table that holds tenants.
func (Tenant) TableName() string { return "tenants" }

// Get returns the custom attribute key from Data.
func (t *Tenant) Get(key string) (any, bool) {
	if t.Data.V == nil {
		return nil, false
	}
	value, ok := t.Data.V[key]

	return value, ok
}

// String returns the custom attribute key as a string, or "".
func (t *Tenant) String(key string) string {
	value, ok := t.Get(key)
	if !ok || value == nil {
		return ""
	}
	if s, ok := value.(string); ok {
		return s
	}

	return fmt.Sprint(value)
}

// Bool returns the custom attribute key as a bool, and whether it was set.
func (t *Tenant) Bool(key string) (bool, bool) {
	value, ok := t.Get(key)
	if !ok {
		return false, false
	}
	b, ok := value.(bool)

	return b, ok
}

// Set changes the custom attribute key in memory. Save it with
// [Tenancy.Update].
func (t *Tenant) Set(key string, value any) {
	if t.Data.V == nil {
		t.Data.V = map[string]any{}
	}
	t.Data.V[key] = value
}

// Decode decodes the tenant's data into v, such as a struct of your own
// settings.
func (t *Tenant) Decode(v any) error {
	raw, err := json.Marshal(t.Data.V)
	if err != nil {
		return err
	}

	return json.Unmarshal(raw, v)
}

// Reserved data keys. They're shared with the Laravel Rust package.
const (
	// DataDBName overrides the derived database name.
	DataDBName = "tenancy_db_name"
	// DataDBConnection names the template connection the tenant's database
	// copies.
	DataDBConnection = "tenancy_db_connection"
	// DataDBUsername overrides the user the tenant's database connects as.
	DataDBUsername = "tenancy_db_username"
	// DataDBPassword overrides the password the tenant's database connects
	// with.
	DataDBPassword = "tenancy_db_password"
	// DataDBHost overrides the host of the tenant's database server.
	DataDBHost = "tenancy_db_host"
	// DataDBURL replaces the tenant's whole database URL.
	DataDBURL = "tenancy_db_url"
	// DataCreateDatabase set to false skips creating (and deleting) the
	// tenant's database, such as for a database that already exists.
	DataCreateDatabase = "tenancy_create_database"
	// DataMaintenance holds the tenant's maintenance mode settings.
	DataMaintenance = "tenancy_maintenance_mode"
	// DataPending marks a pending tenant that no one has claimed yet.
	DataPending = "tenancy_pending_since"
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

var validID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,190}$`)

// ValidID reports whether id may be a tenant ID. IDs are used in database
// names, cache keys, and paths, so they're limited to letters, digits,
// dashes, and underscores.
func ValidID(id string) bool {
	return validID.MatchString(id)
}

// InvalidIDError is returned for a tenant ID that [ValidID] rejects.
type InvalidIDError struct{ ID string }

func (e *InvalidIDError) Error() string {
	return fmt.Sprintf("tenancy: the tenant ID %q isn't valid: use letters, digits, dashes, and underscores", e.ID)
}

// StatusCode makes an invalid ID a 422.
func (e *InvalidIDError) StatusCode() int { return 422 }
