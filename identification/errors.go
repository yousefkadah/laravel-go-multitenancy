package identification

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/web"
)

// ErrCouldNotIdentify matches every [*Error] with errors.Is. It's the
// TenantCouldNotBeIdentified error of the Laravel Rust package.
var ErrCouldNotIdentify = errors.New("tenancy: the tenant couldn't be identified")

// ErrCentralDomainAccess is the error a tenant route answers with on a
// central domain, and a central route on any other host: a 404. It's the
// CentralDomainAccess error of the Laravel Rust package.
var ErrCentralDomainAccess error = &statusError{message: "tenancy: this route doesn't answer on this domain", status: http.StatusNotFound}

type statusError struct {
	message string
	status  int
}

// Error returns the message.
func (e *statusError) Error() string { return e.message }

// StatusCode returns the status.
func (e *statusError) StatusCode() int { return e.status }

// Error is returned when a request's tenant couldn't be identified. It
// wraps the resolver's error, usually a *tenant.NotFoundError, and renders
// with its status: a 404 for a missing tenant.
type Error struct {
	// Strategy is the strategy that failed.
	Strategy Strategy
	// Identifier is what the request named the tenant with, if anything.
	Identifier string
	// Err is the resolver's error.
	Err error
}

// Error describes the error.
func (e *Error) Error() string {
	return fmt.Sprintf("tenancy: the tenant couldn't be identified by %s %q: %v", e.Strategy, e.Identifier, e.Err)
}

// Unwrap returns the resolver's error.
func (e *Error) Unwrap() error { return e.Err }

// Is makes errors.Is(err, ErrCouldNotIdentify) true.
func (e *Error) Is(target error) bool { return target == ErrCouldNotIdentify }

// StatusCode is the resolver error's status, such as 404.
func (e *Error) StatusCode() int { return web.StatusOf(e.Err) }
