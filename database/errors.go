package database

import (
	"errors"
	"fmt"
)

// ErrInvalidName matches every [*InvalidNameError] with errors.Is. It's the
// InvalidDatabaseName error of the Laravel Rust package.
var ErrInvalidName = errors.New("tenancy: invalid database name")

// ErrAlreadyExists matches every [*AlreadyExistsError] with errors.Is. It's
// the DatabaseAlreadyExists error of the Laravel Rust package.
var ErrAlreadyExists = errors.New("tenancy: database already exists")

// InvalidNameError is returned for a tenant database name that isn't a
// plain identifier, so a name never reaches DDL or a path unchecked.
type InvalidNameError struct{ Name string }

// Error describes the error.
func (e *InvalidNameError) Error() string {
	return fmt.Sprintf("tenancy: the database name %q isn't valid: use letters, digits, dashes, underscores, and dots", e.Name)
}

// Is makes errors.Is(err, ErrInvalidName) true.
func (e *InvalidNameError) Is(target error) bool { return target == ErrInvalidName }

// StatusCode makes the error a 422.
func (e *InvalidNameError) StatusCode() int { return 422 }

// AlreadyExistsError is returned when a new tenant's database already
// exists. The package never hands a new tenant a database it didn't create,
// since it may hold another tenant's data.
type AlreadyExistsError struct {
	Tenant   string
	Database string
}

// Error describes the error.
func (e *AlreadyExistsError) Error() string {
	return fmt.Sprintf("tenancy: tenant %s's database %s already exists: delete it, or set the tenant's tenancy_create_database to false to use it", e.Tenant, e.Database)
}

// Is makes errors.Is(err, ErrAlreadyExists) true.
func (e *AlreadyExistsError) Is(target error) bool { return target == ErrAlreadyExists }

// StatusCode makes the error a 409 Conflict.
func (e *AlreadyExistsError) StatusCode() int { return 409 }
