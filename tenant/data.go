package tenant

// Reserved data keys. They're shared with the Laravel Rust package.
const (
	// DataDBName overrides the derived database name.
	DataDBName = "tenancy_db_name"
	// DataDBConnection names the template connection the tenant's database
	// copies.
	DataDBConnection = "tenancy_db_connection"
	// DataDBUsername overrides the user the tenant's database connects as.
	DataDBUsername = "tenancy_db_username"
	// DataDBPassword overrides the password the tenant's database connects
	// with.
	DataDBPassword = "tenancy_db_password"
	// DataDBHost overrides the host of the tenant's database server.
	DataDBHost = "tenancy_db_host"
	// DataDBURL replaces the tenant's whole database URL.
	DataDBURL = "tenancy_db_url"
	// DataCreateDatabase set to false skips creating (and deleting) the
	// tenant's database, such as for a database that already exists.
	DataCreateDatabase = "tenancy_create_database"
	// DataMaintenance holds the tenant's maintenance mode settings.
	DataMaintenance = "tenancy_maintenance_mode"
	// DataPending marks a pending tenant that no one has claimed yet.
	DataPending = "tenancy_pending_since"
)
