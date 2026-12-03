package lifecycle

import (
	"fmt"
	"strings"
)

// ExecutionMode is when lifecycle pipelines run.
type ExecutionMode string

const (
	// Sync runs pipelines during the call that creates or deletes the
	// tenant. It's the default.
	Sync ExecutionMode = "sync"
	// Queued runs pipelines in a queued job (TENANCY_QUEUE_LIFECYCLE=true).
	Queued ExecutionMode = "queued"
)

// String returns the mode's name.
func (m ExecutionMode) String() string { return string(m) }

// Valid reports whether m is sync or queued.
func (m ExecutionMode) Valid() bool { return m == Sync || m == Queued }

// ParseExecutionMode returns the mode named s; empty is sync.
func ParseExecutionMode(s string) (ExecutionMode, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return Sync, nil
	}
	if m := ExecutionMode(s); m.Valid() {
		return m, nil
	}

	return "", fmt.Errorf("tenancy: %q isn't a lifecycle execution mode: use sync or queued", s)
}

// ModeOf returns Queued when queued is true, as TENANCY_QUEUE_LIFECYCLE
// says, and Sync otherwise.
func ModeOf(queued bool) ExecutionMode {
	if queued {
		return Queued
	}

	return Sync
}
