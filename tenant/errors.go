package tenant

import (
	"errors"
	"fmt"
)

// ErrNotFound matches every [*NotFoundError] with errors.Is. It's the
// TenantNotFound error of the Laravel Rust package.
var ErrNotFound = errors.New("tenancy: tenant not found")

// ErrNotInitialized is returned (or panicked with, by [MustCurrent]) when
// code that needs a tenant runs outside one.
var ErrNotInitialized = errors.New("tenancy: no tenant is active: run this code on a tenant route, in a tenant's job, or inside tenancy.Run")

// NotFoundError is returned when no tenant matches. It renders as a 404.
type NotFoundError struct {
	// By says what was looked up, such as id or domain.
	By string
	// Value is the value that matched no tenant.
	Value string
}

// Error describes the error.
func (e *NotFoundError) Error() string {
	return fmt.Sprintf("tenancy: no tenant has the %s %q", e.By, e.Value)
}

// Is makes errors.Is(err, ErrNotFound) true.
func (e *NotFoundError) Is(target error) bool { return target == ErrNotFound }

// StatusCode makes a missing tenant a 404.
func (e *NotFoundError) StatusCode() int { return 404 }

// InvalidIDError is returned for a tenant ID that [ValidID] rejects.
type InvalidIDError struct{ ID string }

// Error describes the error.
func (e *InvalidIDError) Error() string {
	return fmt.Sprintf("tenancy: the tenant ID %q isn't valid: use letters, digits, dashes, and underscores", e.ID)
}

// StatusCode makes an invalid ID a 422.
func (e *InvalidIDError) StatusCode() int { return 422 }
