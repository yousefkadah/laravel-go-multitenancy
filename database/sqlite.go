package database

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// SQLiteManager keeps each tenant in a database file beside the central
// database file (or in database/ when the central database is in memory).
type SQLiteManager struct{}

// DefaultSuffix makes tenant database files end in .sqlite.
func (SQLiteManager) DefaultSuffix() string { return ".sqlite" }

func (SQLiteManager) path(target *Target) string {
	rest := strings.TrimPrefix(strings.TrimPrefix(target.Template.URL, "sqlite:"), "//")
	central, _, _ := strings.Cut(rest, "?")
	dir := "database"
	if central != "" && central != ":memory:" {
		dir = filepath.Dir(central)
	}
	if !filepath.IsAbs(dir) && target.BasePath != "" {
		dir = filepath.Join(target.BasePath, dir)
	}

	return filepath.Join(dir, target.Name)
}

// Configure points the tenant's URL at its own file.
func (m SQLiteManager) Configure(target *Target) error {
	target.Config = target.Template
	target.Config.URL = "sqlite:" + m.path(target)

	return nil
}

// Create creates the database file.
func (m SQLiteManager) Create(_ context.Context, target *Target) error {
	path := m.path(target)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if errors.Is(err, os.ErrExist) {
		return nil
	}
	if err != nil {
		return err
	}

	return file.Close()
}

// Delete removes the database file and its journal files.
func (m SQLiteManager) Delete(_ context.Context, target *Target) error {
	path := m.path(target)
	var errs []error
	for _, file := range []string{path, path + "-wal", path + "-shm", path + "-journal"} {
		if err := os.Remove(file); err != nil && !errors.Is(err, os.ErrNotExist) {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

// Exists reports whether the database file exists.
func (m SQLiteManager) Exists(_ context.Context, target *Target) (bool, error) {
	_, err := os.Stat(m.path(target))
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}

	return err == nil, err
}
