# Tenant databases

By default every tenant gets its own database, created from a template
connection: the default connection, or the one `TENANCY_DB_TEMPLATE_CONNECTION`
names. The tenant's database name is `TENANCY_DB_PREFIX` + ID +
`TENANCY_DB_SUFFIX`: `tenantacme`, or `tenantacme.sqlite` on SQLite.

## Managers

The template URL's scheme picks the database manager:

| Scheme | Manager | Each tenant gets |
|---|---|---|
| `sqlite:` | `SQLiteDatabaseManager` | a file beside the central database file (`database/` if the central database is in memory) |
| `postgres:`, `postgresql:` | `PostgresDatabaseManager` | a database on the same server |
| `postgres:` with `TENANCY_POSTGRES_MODE=schema` | `PostgresSchemaManager` | a schema in the central database, selected with `search_path` |
| `mysql:`, `mariadb:` | `MySQLDatabaseManager` | a database on the same server |

The connecting user needs permission to create and drop databases (or
schemas). Names are validated and quoted; creating a tenant whose database
already exists fails with `*tenancy.DatabaseExistsError`, so a new tenant
never inherits someone else's data.

Add or replace a manager by implementing `tenancy.DatabaseManager`
(`Configure`, `Create`, `Delete`, `Exists`):

```go
cfg.Database.Managers = map[string]tenancy.DatabaseManager{"cockroach": myManager{}}
```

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
