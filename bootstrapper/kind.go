package bootstrapper

import (
	"fmt"
	"strings"
)

// Kind names a bootstrapper, as TENANCY_BOOTSTRAPPERS lists them. Kinds of
// your own are any other name, such as search.
type Kind string

// The built-in kinds, in the order they run.
const (
	Database   Kind = "database"
	Cache      Kind = "cache"
	Filesystem Kind = "filesystem"
	Queue      Kind = "queue"
	Session    Kind = "session"
	Redis      Kind = "redis"
	Log        Kind = "log"
	URL        Kind = "url"
)

// Kinds are the built-in kinds, in the order they run.
var Kinds = []Kind{Database, Cache, Filesystem, Queue, Session, Redis, Log, URL}

// AlwaysOn are the kinds that run whatever TENANCY_BOOTSTRAPPERS says: they
// only add the tenant to what the context reports, so they can't leak one
// tenant's data into another.
var AlwaysOn = []Kind{Session, Log, URL}

// Defaults are the kinds TENANCY_BOOTSTRAPPERS turns on when it's unset.
var Defaults = []Kind{Database, Cache, Filesystem, Queue}

// String returns the kind's name.
func (k Kind) String() string { return string(k) }

// Valid reports whether k is a built-in kind.
func (k Kind) Valid() bool {
	for _, kind := range Kinds {
		if k == kind {
			return true
		}
	}

	return false
}

// ParseKind returns the built-in kind named s.
func ParseKind(s string) (Kind, error) {
	if k := Kind(strings.ToLower(strings.TrimSpace(s))); k.Valid() {
		return k, nil
	}
	names := make([]string, len(Kinds))
	for i, k := range Kinds {
		names[i] = string(k)
	}

	return "", fmt.Errorf("TENANCY_BOOTSTRAPPERS names %q, which isn't a bootstrapper: use %s", s, strings.Join(names, ", "))
}

// ParseKinds parses a comma separated list of kinds, such as the value of
// TENANCY_BOOTSTRAPPERS.
func ParseKinds(list string) ([]Kind, error) {
	var kinds []Kind
	for part := range strings.SplitSeq(list, ",") {
		if strings.TrimSpace(part) == "" {
			continue
		}
		k, err := ParseKind(part)
		if err != nil {
			return nil, err
		}
		kinds = append(kinds, k)
	}

	return kinds, nil
}
