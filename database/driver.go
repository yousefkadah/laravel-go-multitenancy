package database

import (
	"fmt"
	"strings"
)

// Driver is the kind of database server a connection URL points at, named
// by the URL's scheme. Managers are registered by driver.
type Driver string

// The built-in drivers.
const (
	SQLite   Driver = "sqlite"
	Postgres Driver = "postgres"
	MySQL    Driver = "mysql"
	MariaDB  Driver = "mariadb"
)

// Drivers are the built-in drivers.
var Drivers = []Driver{SQLite, Postgres, MySQL, MariaDB}

// String returns the driver's name.
func (d Driver) String() string { return string(d) }

// Valid reports whether d is a built-in driver.
func (d Driver) Valid() bool {
	for _, driver := range Drivers {
		if d == driver {
			return true
		}
	}

	return false
}

// normalize lowercases a scheme and folds aliases such as postgresql.
func normalize(s string) Driver {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "postgresql" {
		return Postgres
	}

	return Driver(s)
}

// ParseDriver returns the built-in driver named s, such as postgres or
// postgresql.
func ParseDriver(s string) (Driver, error) {
	if d := normalize(s); d.Valid() {
		return d, nil
	}

	return "", fmt.Errorf("tenancy: %q isn't a database driver: use sqlite, postgres, mysql, or mariadb", s)
}

// DriverOf returns the driver of a connection URL, such as postgres for
// postgres://localhost/app. It may be a driver of your own.
func DriverOf(url string) Driver {
	scheme, _, _ := strings.Cut(url, ":")

	return normalize(scheme)
}
