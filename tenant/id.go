package tenant

import (
	"context"
	"regexp"
	"uuid"
)

var validID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,190}$`)

// ValidID reports whether id may be a tenant ID. IDs are used in database
// names, cache keys, and paths, so they're limited to letters, digits,
// dashes, and underscores.
func ValidID(id string) bool {
	return validID.MatchString(id)
}

// IDGenerator generates the IDs of tenants created without one. Set
// tenancy.Config.IDGenerator to use your own, such as short random slugs.
// Generated IDs must pass [ValidID].
type IDGenerator interface {
	NewID(ctx context.Context) (string, error)
}

// IDGeneratorFunc is a function that is an [IDGenerator].
type IDGeneratorFunc func(ctx context.Context) (string, error)

// NewID calls f.
func (f IDGeneratorFunc) NewID(ctx context.Context) (string, error) { return f(ctx) }

// UUIDv7 generates lowercase, hyphenated UUIDv7s, such as
// 019ae3c8-6c2b-7d1e-9a43-5f0c2b1d8e77. It's the default [IDGenerator],
// shared with the Laravel Rust package. UUIDv7s sort by creation time.
type UUIDv7 struct{}

// NewID returns a new UUIDv7.
func (UUIDv7) NewID(context.Context) (string, error) { return uuid.NewV7().String(), nil }
