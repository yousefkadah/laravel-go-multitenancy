package database

import (
	"context"

	"go.laravel.com/db"
)

// PostgresSchemaManager keeps each tenant in a schema of the template
// database, selected with search_path on each of the tenant's connections
// (TENANCY_POSTGRES_MODE=schema).
type PostgresSchemaManager struct{}

// Configure keeps the template's database and sets search_path.
func (PostgresSchemaManager) Configure(target *Target) error {
	target.Config = target.Template
	target.Config.Init = append([]string{"set search_path to " + QuotePostgres(target.Name)}, target.Template.Init...)

	return nil
}

// Create runs create schema.
func (PostgresSchemaManager) Create(ctx context.Context, target *Target) error {
	conn, err := Server(target, "/"+databaseOf(target.Template.URL))
	if err != nil {
		return err
	}
	defer conn.Close()
	_, err = conn.Exec(ctx, "create schema if not exists "+QuotePostgres(target.Name))

	return err
}

// Delete runs drop schema cascade.
func (PostgresSchemaManager) Delete(ctx context.Context, target *Target) error {
	conn, err := Server(target, "/"+databaseOf(target.Template.URL))
	if err != nil {
		return err
	}
	defer conn.Close()
	_, err = conn.Exec(ctx, "drop schema if exists "+QuotePostgres(target.Name)+" cascade")

	return err
}

// Exists looks the schema up in information_schema.
func (PostgresSchemaManager) Exists(ctx context.Context, target *Target) (bool, error) {
	conn, err := Server(target, "/"+databaseOf(target.Template.URL))
	if err != nil {
		return false, err
	}
	defer conn.Close()

	return db.Table("information_schema.schemata").On(conn).WhereEq("schema_name", target.Name).Exists(ctx)
}
