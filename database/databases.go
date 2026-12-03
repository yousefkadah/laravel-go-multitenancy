package database

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/db"

	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// Options configure [Databases]. The tenancy package fills them from
// tenancy.Config.
type Options struct {
	// Prefix and Suffix surround a tenant's ID in its database name.
	Prefix, Suffix string
	// SuffixSet is true when Suffix was configured, even empty; otherwise a
	// manager's DefaultSuffix applies.
	SuffixSet bool
	// TemplateConnection names the connection tenant databases copy; empty
	// is the default connection.
	TemplateConnection string
	// Managers are the managers by driver.
	Managers Registry
	// Drivers are the database drivers that may open tenant databases.
	Drivers []db.Driver
	// ConnectionsPerTenant limits each tenant pool's open connections.
	ConnectionsPerTenant int
	// MaxPools is how many tenant pools stay open at once.
	MaxPools int
	// App is the application's configuration, for its connections and base
	// path.
	App *config.Config
}

// Databases is the tenant databases of an application: it names them,
// finds their managers, and pools their connections.
type Databases struct {
	opts  Options
	conns *Connections
}

// New returns the tenant databases that opts describe.
func New(opts Options) *Databases {
	if opts.Managers == nil {
		opts.Managers = DefaultManagers(PostgresDatabase)
	}

	return &Databases{opts: opts, conns: NewConnections(max(opts.MaxPools, 1))}
}

// Manager returns the manager registered for driver.
func (d *Databases) Manager(driver Driver) (Manager, bool) {
	m, ok := d.opts.Managers[driver]

	return m, ok
}

// Target returns the description of t's database and the manager that
// handles it.
func (d *Databases) Target(ctx context.Context, t *tenant.Tenant) (*Target, Manager, error) {
	app := d.opts.App
	if app == nil {
		return nil, nil, errors.New("tenancy: tenant databases need the application's configuration")
	}
	connection := cmp.Or(t.String(tenant.DataDBConnection), d.opts.TemplateConnection)
	template, err := templateConnection(app.Database.Connection, app.Database.Default, app.Database.Connections, connection)
	if err != nil {
		return nil, nil, err
	}
	if override := t.String(tenant.DataDBURL); override != "" {
		template.URL = override
	}
	driver := DriverOf(template.URL)
	manager, ok := d.Manager(driver)
	if !ok {
		return nil, nil, fmt.Errorf("tenancy: tenant databases don't support %q URLs: add a database.Manager for it to Config.Database.Managers", driver)
	}

	suffix := d.opts.Suffix
	if suffixer, ok := manager.(Suffixer); ok && !d.opts.SuffixSet {
		suffix = suffixer.DefaultSuffix()
	}
	name := cmp.Or(t.String(tenant.DataDBName), d.opts.Prefix+t.ID+suffix)
	if err := CheckName(name); err != nil {
		return nil, nil, err
	}

	target := &Target{
		Tenant:   t,
		Name:     name,
		Driver:   driver,
		Template: db.Config{URL: template.URL, MaxConnections: d.opts.ConnectionsPerTenant, TimePrecision: template.TimePrecision, Init: template.Init, Name: "tenant:" + t.ID},
		Central:  tenant.CentralDB(ctx),
		Drivers:  d.opts.Drivers,
		BasePath: app.App.BasePath,
	}
	if t.String(tenant.DataDBURL) != "" {
		target.Config = target.Template
	} else if err := manager.Configure(target); err != nil {
		return nil, nil, err
	}
	if err := applyCredentials(target, t); err != nil {
		return nil, nil, err
	}

	return target, manager, nil
}

// templateConnection returns the connection settings that tenant databases
// copy: the named connection, or the default one.
func templateConnection(base config.Connection, defaultName string, named map[string]config.Connection, name string) (config.Connection, error) {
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
func applyCredentials(target *Target, t *tenant.Tenant) error {
	user, password, host := t.String(tenant.DataDBUsername), t.String(tenant.DataDBPassword), t.String(tenant.DataDBHost)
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

// Connection returns the connection pool of t's database, opening it on
// first use. Pools are reused across requests and closed when the least
// recently used one has to make room.
func (d *Databases) Connection(ctx context.Context, t *tenant.Tenant) (*db.DB, error) {
	target, _, err := d.Target(ctx, t)
	if err != nil {
		return nil, err
	}
	key := t.ID + "\x00" + target.Config.URL + "\x00" + strings.Join(target.Config.Init, ";")

	return d.conns.Get(key, t.ID, func() (*db.DB, error) {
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

// Exists reports whether t's database exists.
func (d *Databases) Exists(ctx context.Context, t *tenant.Tenant) (bool, error) {
	target, manager, err := d.Target(ctx, t)
	if err != nil {
		return false, err
	}

	return manager.Exists(tenant.Central(ctx), target)
}

// Forget closes the pools of the tenant with id.
func (d *Databases) Forget(id string) { d.conns.Forget(id) }

// Close closes every tenant pool.
func (d *Databases) Close() { d.conns.Close() }
