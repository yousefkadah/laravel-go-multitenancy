// Package database creates, deletes, and connects to tenant databases.
//
// A [Manager] handles one kind of database server, chosen by the [Driver]
// of the template connection's URL: [SQLiteManager] (a file per tenant),
// [PostgresManager] (a database per tenant), [PostgresSchemaManager] (a
// schema per tenant, selected with search_path), and [MySQLManager] (a
// database per tenant, MySQL and MariaDB). [Databases] derives each
// tenant's [Target] from the configuration and keeps a bounded pool of
// tenant connections ([Connections]).
//
// Add a database server by implementing Manager and registering it under
// its driver in tenancy.Config.Database.Managers.
package database
