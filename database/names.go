package database

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"go.laravel.com/db"
)

var validName = regexp.MustCompile(`^[A-Za-z0-9_-][A-Za-z0-9_.-]{0,62}$`)

// CheckName refuses database names that aren't plain identifiers, so a
// name never reaches DDL or a path unchecked.
func CheckName(name string) error {
	if !validName.MatchString(name) || strings.Contains(name, "..") {
		return &InvalidNameError{Name: name}
	}

	return nil
}

// QuotePostgres quotes a PostgreSQL identifier.
func QuotePostgres(name string) string { return `"` + strings.ReplaceAll(name, `"`, `""`) + `"` }

// QuoteMySQL quotes a MySQL identifier.
func QuoteMySQL(name string) string { return "`" + strings.ReplaceAll(name, "`", "``") + "`" }

// replacePath returns rawURL with its path set to /name.
func replacePath(rawURL, name string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("tenancy: the template database URL isn't valid: %w", err)
	}
	u.Path, u.RawPath = "/"+name, ""

	return u.String(), nil
}

// databaseOf returns the database a URL names.
func databaseOf(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}

	return strings.TrimPrefix(u.Path, "/")
}

// Server opens a one-connection pool on the target's server, on the
// database at path (/postgres for PostgreSQL, / for MySQL), for DDL. Close
// it when done.
func Server(target *Target, path string) (*db.DB, error) {
	u, err := url.Parse(target.Config.URL)
	if err != nil {
		return nil, err
	}
	u.Path, u.RawPath = path, ""
	cfg := target.Config
	cfg.URL, cfg.MaxConnections, cfg.Init, cfg.Name = u.String(), 1, nil, "tenancy:server"

	return db.Open(cfg, target.Drivers...)
}
