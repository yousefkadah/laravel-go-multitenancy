package database

import (
	"context"

	"go.laravel.com/db"
)

// PostgresManager keeps each tenant in a PostgreSQL database of its own on
// the template connection's server.
type PostgresManager struct{}

// Configure points the tenant's URL at its database.
func (PostgresManager) Configure(target *Target) error {
	target.Config = target.Template
	u, err := replacePath(target.Template.URL, target.Name)
	target.Config.URL = u

	return err
}

// Create runs create database.
func (PostgresManager) Create(ctx context.Context, target *Target) error {
	conn, err := Server(target, "/postgres")
	if err != nil {
		return err
	}
	defer conn.Close()
	_, err = conn.Exec(ctx, "create database "+QuotePostgres(target.Name))

	return err
}

// Delete runs drop database, ending the database's other connections.
func (PostgresManager) Delete(ctx context.Context, target *Target) error {
	conn, err := Server(target, "/postgres")
	if err != nil {
		return err
	}
	defer conn.Close()
	if _, err = conn.Exec(ctx, "drop database if exists "+QuotePostgres(target.Name)+" with (force)"); err != nil {
		// PostgreSQL before 13 has no force option.
		_, err = conn.Exec(ctx, "drop database if exists "+QuotePostgres(target.Name))
	}

	return err
}

// Exists looks the database up in pg_database.
func (PostgresManager) Exists(ctx context.Context, target *Target) (bool, error) {
	conn, err := Server(target, "/postgres")
	if err != nil {
		return false, err
	}
	defer conn.Close()

	return db.Table("pg_database").On(conn).WhereEq("datname", target.Name).Exists(ctx)
}
