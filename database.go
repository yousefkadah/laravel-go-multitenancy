package tenancy

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/db"
)

type configConnection = config.Connection

// DatabaseTarget describes one tenant's database for a [DatabaseManager].
type DatabaseTarget struct {
	// Tenant is the tenant whose database this is.
	Tenant *Tenant
	// Name is the tenant database's name, such as tenantacme. On SQLite, it
	// is the file name, such as tenantacme.sqlite.
	Name string
	// Template is the connection the tenant's database copies.
	Template db.Config
	// Config is the tenant database's connection. Configure fills it.
	Config db.Config
	// Central is the central database.
	Central *db.DB
	// Drivers are the drivers that may open the database.
	Drivers []db.Driver
	// BasePath is the application's base path, for relative SQLite paths.
	BasePath string
}

// DatabaseManager creates, deletes, and connects to tenant databases of one
// kind, chosen by the template URL's scheme. Replace or add managers with
// Config.Database.Managers.
type DatabaseManager interface {
	// Configure fills target.Config from target.Template and target.Name.
	Configure(target *DatabaseTarget) error
	// Create creates the database.
	Create(ctx context.Context, target *DatabaseTarget) error
	// Delete deletes the database and everything in it.
	Delete(ctx context.Context, target *DatabaseTarget) error
	// Exists reports whether the database exists.
	Exists(ctx context.Context, target *DatabaseTarget) (bool, error)
}

func defaultManagers(postgresMode string) map[string]DatabaseManager {
	var postgres DatabaseManager = PostgresDatabaseManager{}
	if postgresMode == "schema" {
		postgres = PostgresSchemaManager{}
	}

	return map[string]DatabaseManager{
		"sqlite":     SQLiteDatabaseManager{},
		"postgres":   postgres,
		"postgresql": postgres,
		"mysql":      MySQLDatabaseManager{},
		"mariadb":    MySQLDatabaseManager{},
	}
}

var validName = regexp.MustCompile(`^[A-Za-z0-9_-][A-Za-z0-9_.-]{0,62}$`)

// checkName refuses database names that aren't plain identifiers, so a
// name never reaches DDL or a path unchecked.
func checkName(name string) error {
	if !validName.MatchString(name) || strings.Contains(name, "..") {
		return fmt.Errorf("tenancy: the database name %q isn't valid: use letters, digits, dashes, underscores, and dots", name)
	}

	return nil
}

// Target returns the description of tenant's database.
func (t *Tenancy) Target(ctx context.Context, tenant *Tenant) (*DatabaseTarget, DatabaseManager, error) {
	t.mu.RLock()
	cfg, appCfg, managers := t.cfg, t.appCfg, t.managers
	t.mu.RUnlock()

	connection := cmp.Or(tenant.String(DataDBConnection), cfg.Database.TemplateConnection)
	template, err := templateConnection(appCfg.Database.Connection, appCfg.Database.Default, appCfg.Database.Connections, connection)
	if err != nil {
		return nil, nil, err
	}
	if override := tenant.String(DataDBURL); override != "" {
		template.URL = override
	}
	scheme, _, _ := strings.Cut(template.URL, ":")
	scheme = strings.ToLower(scheme)
	manager, ok := managers[scheme]
	if !ok {
		return nil, nil, fmt.Errorf("tenancy: tenant databases don't support %q URLs: add a DatabaseManager for it to Config.Database.Managers", scheme)
	}

	suffix := cfg.Database.Suffix
	if !cfg.Database.suffixSet && scheme == "sqlite" {
		suffix = ".sqlite"
	}
	name := cmp.Or(tenant.String(DataDBName), cfg.Database.Prefix+tenant.ID+suffix)
	if err := checkName(name); err != nil {
		return nil, nil, err
	}

	target := &DatabaseTarget{
		Tenant:   tenant,
		Name:     name,
		Template: db.Config{URL: template.URL, MaxConnections: cfg.ConnectionsPerTenant, TimePrecision: template.TimePrecision, Init: template.Init, Name: "tenant:" + tenant.ID},
		Central:  centralDB(ctx),
		Drivers:  cfg.Drivers,
		BasePath: appCfg.App.BasePath,
	}
	if tenant.String(DataDBURL) != "" {
		target.Config = target.Template
	} else if err := manager.Configure(target); err != nil {
		return nil, nil, err
	}
	if err := applyCredentials(target, tenant); err != nil {
		return nil, nil, err
	}

	return target, manager, nil
}

// templateConnection returns the connection settings that tenant databases
// copy: the named connection, or the default one.
func templateConnection(base configConnection, defaultName string, named map[string]configConnection, name string) (configConnection, error) {
	if name == "" {
		name = defaultName
	}
	if name == "" {
		if base.URL == "" {
			return base, errors.New("tenancy: the application has no default database to copy for tenants: set DATABASE_URL or TENANCY_DB_TEMPLATE_CONNECTION")
		}

		return base, nil
	}
	conn, ok := named[name]
	if !ok {
		return conn, fmt.Errorf("tenancy: the template connection %q isn't in config.Database.Connections", name)
	}

	return conn, nil
}

// applyCredentials applies a tenant's tenancy_db_username, _password, and
// _host to its URL.
func applyCredentials(target *DatabaseTarget, tenant *Tenant) error {
	user, password, host := tenant.String(DataDBUsername), tenant.String(DataDBPassword), tenant.String(DataDBHost)
	if user == "" && password == "" && host == "" {
		return nil
	}
	u, err := url.Parse(target.Config.URL)
	if err != nil {
		return fmt.Errorf("tenancy: the tenant database URL isn't valid: %w", err)
	}
	if user != "" || password != "" {
		name := cmp.Or(user, u.User.Username())
		if password == "" {
			password, _ = u.User.Password()
		}
		u.User = url.UserPassword(name, password)
	}
	if host != "" {
		if port := u.Port(); port != "" && !strings.Contains(host, ":") {
			host += ":" + port
		}
		u.Host = host
	}
	target.Config.URL = u.String()

	return nil
}

// Connection returns the connection pool of tenant's database, opening it on
// first use. Pools are reused across requests and closed when the least
// recently used one has to make room (Config.MaxTenantConnections).
func (t *Tenancy) Connection(ctx context.Context, tenant *Tenant) (*db.DB, error) {
	target, _, err := t.Target(ctx, tenant)
	if err != nil {
		return nil, err
	}
	key := tenant.ID + "\x00" + target.Config.URL + "\x00" + strings.Join(target.Config.Init, ";")

	return t.conns.get(key, tenant.ID, func() (*db.DB, error) {
		cfg := target.Config
		cfg.BasePath = target.BasePath
		conn, err := db.Open(cfg, target.Drivers...)
		if err != nil {
			return nil, err
		}
		if central := target.Central; central != nil {
			conn = conn.WithMorphs(central.Morphs()...)
		}

		return conn, nil
	})
}

// connections caches tenant connection pools.
type connections struct {
	mu    sync.Mutex
	max   int
	pools map[string]*pool
}

type pool struct {
	conn   *db.DB
	tenant string
	used   time.Time
}

func newConnections(max int) *connections {
	return &connections{max: max, pools: map[string]*pool{}}
}

func (c *connections) get(key, tenant string, open func() (*db.DB, error)) (*db.DB, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if p, ok := c.pools[key]; ok {
		p.used = time.Now()
		return p.conn, nil
	}
	conn, err := open()
	if err != nil {
		return nil, err
	}
	if len(c.pools) >= c.max {
		c.evictOldest()
	}
	c.pools[key] = &pool{conn: conn, tenant: tenant, used: time.Now()}

	return conn, nil
}

// evictOldest closes the least recently used pool after a grace period, so
// requests still using it can finish.
func (c *connections) evictOldest() {
	var oldest string
	for key, p := range c.pools {
		if oldest == "" || p.used.Before(c.pools[oldest].used) {
			oldest = key
		}
	}
	if p, ok := c.pools[oldest]; ok {
		delete(c.pools, oldest)
		time.AfterFunc(time.Minute, func() { _ = p.conn.Close() })
	}
}

// forget closes every pool of tenant, such as after its database is deleted.
func (c *connections) forget(tenant string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for key, p := range c.pools {
		if p.tenant == tenant {
			delete(c.pools, key)
			_ = p.conn.Close()
		}
	}
}

func (c *connections) closeAll() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for key, p := range c.pools {
		delete(c.pools, key)
		_ = p.conn.Close()
	}
}

// Close closes every tenant connection pool.
func (t *Tenancy) Close() {
	t.mu.RLock()
	conns := t.conns
	t.mu.RUnlock()
	if conns != nil {
		conns.closeAll()
	}
}

// SQLiteDatabaseManager keeps each tenant in a database file beside the
// central database file (or in database/ when the central database is in
// memory).
type SQLiteDatabaseManager struct{}

func (SQLiteDatabaseManager) path(target *DatabaseTarget) string {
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
func (m SQLiteDatabaseManager) Configure(target *DatabaseTarget) error {
	target.Config = target.Template
	target.Config.URL = "sqlite:" + m.path(target)

	return nil
}

// Create creates the database file.
func (m SQLiteDatabaseManager) Create(_ context.Context, target *DatabaseTarget) error {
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
func (m SQLiteDatabaseManager) Delete(_ context.Context, target *DatabaseTarget) error {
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
func (m SQLiteDatabaseManager) Exists(_ context.Context, target *DatabaseTarget) (bool, error) {
	_, err := os.Stat(m.path(target))
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}

	return err == nil, err
}

// replacePath returns rawURL with its path set to /name.
func replacePath(rawURL, name string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("tenancy: the template database URL isn't valid: %w", err)
	}
	u.Path, u.RawPath = "/"+name, ""

	return u.String(), nil
}

// server opens a one-connection pool on the template's server, outside any
// database (postgres for PostgreSQL, none for MySQL).
func server(target *DatabaseTarget, path string) (*db.DB, error) {
	u, err := url.Parse(target.Config.URL)
	if err != nil {
		return nil, err
	}
	u.Path, u.RawPath = path, ""
	cfg := target.Config
	cfg.URL, cfg.MaxConnections, cfg.Init, cfg.Name = u.String(), 1, nil, "tenancy:server"

	return db.Open(cfg, target.Drivers...)
}

// PostgresDatabaseManager keeps each tenant in a PostgreSQL database of its
// own on the template connection's server.
type PostgresDatabaseManager struct{}

// Configure points the tenant's URL at its database.
func (PostgresDatabaseManager) Configure(target *DatabaseTarget) error {
	target.Config = target.Template
	u, err := replacePath(target.Template.URL, target.Name)
	target.Config.URL = u

	return err
}

// Create runs create database.
func (PostgresDatabaseManager) Create(ctx context.Context, target *DatabaseTarget) error {
	conn, err := server(target, "/postgres")
	if err != nil {
		return err
	}
	defer conn.Close()
	_, err = conn.Exec(ctx, "create database "+quotePostgres(target.Name))

	return err
}

// Delete runs drop database, ending the database's other connections.
func (PostgresDatabaseManager) Delete(ctx context.Context, target *DatabaseTarget) error {
	conn, err := server(target, "/postgres")
	if err != nil {
		return err
	}
	defer conn.Close()
	if _, err = conn.Exec(ctx, "drop database if exists "+quotePostgres(target.Name)+" with (force)"); err != nil {
		// PostgreSQL before 13 has no force option.
		_, err = conn.Exec(ctx, "drop database if exists "+quotePostgres(target.Name))
	}

	return err
}

// Exists looks the database up in pg_database.
func (PostgresDatabaseManager) Exists(ctx context.Context, target *DatabaseTarget) (bool, error) {
	conn, err := server(target, "/postgres")
	if err != nil {
		return false, err
	}
	defer conn.Close()

	return db.Table("pg_database").On(conn).WhereEq("datname", target.Name).Exists(ctx)
}

// PostgresSchemaManager keeps each tenant in a schema of the template
// database, selected with search_path on each of the tenant's connections.
type PostgresSchemaManager struct{}

// Configure keeps the template's database and sets search_path.
func (PostgresSchemaManager) Configure(target *DatabaseTarget) error {
	target.Config = target.Template
	target.Config.Init = append([]string{"set search_path to " + quotePostgres(target.Name)}, target.Template.Init...)

	return nil
}

// Create runs create schema.
func (PostgresSchemaManager) Create(ctx context.Context, target *DatabaseTarget) error {
	conn, err := server(target, "/"+databaseOf(target.Template.URL))
	if err != nil {
		return err
	}
	defer conn.Close()
	_, err = conn.Exec(ctx, "create schema if not exists "+quotePostgres(target.Name))

	return err
}

// Delete runs drop schema cascade.
func (PostgresSchemaManager) Delete(ctx context.Context, target *DatabaseTarget) error {
	conn, err := server(target, "/"+databaseOf(target.Template.URL))
	if err != nil {
		return err
	}
	defer conn.Close()
	_, err = conn.Exec(ctx, "drop schema if exists "+quotePostgres(target.Name)+" cascade")

	return err
}

// Exists looks the schema up in information_schema.
func (PostgresSchemaManager) Exists(ctx context.Context, target *DatabaseTarget) (bool, error) {
	conn, err := server(target, "/"+databaseOf(target.Template.URL))
	if err != nil {
		return false, err
	}
	defer conn.Close()

	return db.Table("information_schema.schemata").On(conn).WhereEq("schema_name", target.Name).Exists(ctx)
}

// MySQLDatabaseManager keeps each tenant in a MySQL or MariaDB database of
// its own on the template connection's server.
type MySQLDatabaseManager struct{}

// Configure points the tenant's URL at its database.
func (MySQLDatabaseManager) Configure(target *DatabaseTarget) error {
	target.Config = target.Template
	u, err := replacePath(target.Template.URL, target.Name)
	target.Config.URL = u

	return err
}

// Create runs create database.
func (MySQLDatabaseManager) Create(ctx context.Context, target *DatabaseTarget) error {
	conn, err := server(target, "/")
	if err != nil {
		return err
	}
	defer conn.Close()
	_, err = conn.Exec(ctx, "create database "+quoteMySQL(target.Name))

	return err
}

// Delete runs drop database.
func (MySQLDatabaseManager) Delete(ctx context.Context, target *DatabaseTarget) error {
	conn, err := server(target, "/")
	if err != nil {
		return err
	}
	defer conn.Close()
	_, err = conn.Exec(ctx, "drop database if exists "+quoteMySQL(target.Name))

	return err
}

// Exists looks the database up in information_schema.
func (MySQLDatabaseManager) Exists(ctx context.Context, target *DatabaseTarget) (bool, error) {
	conn, err := server(target, "/")
	if err != nil {
		return false, err
	}
	defer conn.Close()

	return db.Table("information_schema.schemata").On(conn).WhereEq("schema_name", target.Name).Exists(ctx)
}

func quotePostgres(name string) string { return `"` + strings.ReplaceAll(name, `"`, `""`) + `"` }

func quoteMySQL(name string) string { return "`" + strings.ReplaceAll(name, "`", "``") + "`" }

// databaseOf returns the database a URL names.
func databaseOf(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}

	return strings.TrimPrefix(u.Path, "/")
}
