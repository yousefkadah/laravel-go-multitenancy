# Tenant databases

By default every tenant gets its own database, created from a template
connection: the default connection, or the one `TENANCY_DB_TEMPLATE_CONNECTION`
names. The tenant's database name is `TENANCY_DB_PREFIX` + ID +
`TENANCY_DB_SUFFIX`: `tenantacme`, or `tenantacme.sqlite` on SQLite.

## Managers

The template URL's scheme is its driver (`tenancy.DatabaseDriver`), which
picks the database manager:

| Driver | Manager (`database` package) | Each tenant gets |
|---|---|---|
| `sqlite` | `SQLiteManager` | a file beside the central database file (`database/` if the central database is in memory) |
| `postgres` (also `postgresql:` URLs) | `PostgresManager` | a database on the same server |
| `postgres` with `TENANCY_POSTGRES_MODE=schema` | `PostgresSchemaManager` | a schema in the central database, selected with `search_path` |
| `mysql`, `mariadb` | `MySQLManager` | a database on the same server |

The connecting user needs permission to create and drop databases (or
schemas). Names are validated and quoted. Creating a tenant whose database
already exists fails with an error that matches
`errors.Is(err, tenancy.ErrDatabaseAlreadyExists)` (a 409), so a new tenant
never inherits someone else's data. An invalid name matches
`tenancy.ErrInvalidDatabaseName`.

Add or replace a manager by implementing `tenancy.DatabaseManager`
(`Configure`, `Create`, `Delete`, `Exists`) and registering it under its
driver:

```go
cfg.Database.Managers = map[tenancy.DatabaseDriver]tenancy.DatabaseManager{
	"cockroach":    CockroachManager{},    // a driver of your own
	database.MySQL: AuditedMySQLManager{}, // replaces the built-in one
}
```

[Architecture & extending](/architecture#a-database-manager-support-another-database)
has a complete manager.

## Per-tenant overrides

Set these keys in a tenant's data:

| Key | Effect |
|---|---|
| `tenancy_db_name` | the database (or schema, or SQLite file) name |
| `tenancy_db_connection` | a connection in `config.Database.Connections` to copy instead of the template |
| `tenancy_db_username`, `tenancy_db_password` | credentials |
| `tenancy_db_host` | another server |
| `tenancy_db_url` | the whole connection URL |
| `tenancy_create_database` | `false`: the database exists already; the package neither creates nor drops it |

```go
t.Create(ctx, tenancy.NewTenant{ID: "bigcorp", Data: map[string]any{
	"tenancy_db_host": "db-bigcorp.internal",
	"tenancy_db_name": "bigcorp",
}})
```

## Connections

`t.Connection(ctx, tenant)` returns the tenant's `*db.DB`; the database
bootstrapper uses it. `t.Target(ctx, tenant)` describes the database without
connecting, and `t.DatabaseExists`, `t.CreateDatabase`, and `t.DeleteDatabase`
manage it directly. `t.Close()` closes every tenant pool.
