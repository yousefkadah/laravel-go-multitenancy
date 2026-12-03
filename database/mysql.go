package database

import (
	"context"

	"go.laravel.com/db"
)

// MySQLManager keeps each tenant in a MySQL or MariaDB database of its own
// on the template connection's server.
type MySQLManager struct{}

// Configure points the tenant's URL at its database.
func (MySQLManager) Configure(target *Target) error {
	target.Config = target.Template
	u, err := replacePath(target.Template.URL, target.Name)
	target.Config.URL = u

	return err
}

// Create runs create database.
func (MySQLManager) Create(ctx context.Context, target *Target) error {
	conn, err := Server(target, "/")
	if err != nil {
		return err
	}
	defer conn.Close()
	_, err = conn.Exec(ctx, "create database "+QuoteMySQL(target.Name))

	return err
}

// Delete runs drop database.
func (MySQLManager) Delete(ctx context.Context, target *Target) error {
	conn, err := Server(target, "/")
	if err != nil {
		return err
	}
	defer conn.Close()
	_, err = conn.Exec(ctx, "drop database if exists "+QuoteMySQL(target.Name))

	return err
}

// Exists looks the database up in information_schema.
func (MySQLManager) Exists(ctx context.Context, target *Target) (bool, error) {
	conn, err := Server(target, "/")
	if err != nil {
		return false, err
	}
	defer conn.Close()

	return db.Table("information_schema.schemata").On(conn).WhereEq("schema_name", target.Name).Exists(ctx)
}
