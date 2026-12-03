package tenancy

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/queue"

	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// NewTenant describes a tenant to create with [Tenancy.Create].
type NewTenant struct {
	// ID is the tenant's ID, such as acme. When empty, Create generates one
	// with Config.IDGenerator (a UUIDv7 by default).
	ID string
	// Data holds custom attributes, and reserved tenancy_ keys such as
	// tenancy_db_name.
	Data map[string]any
	// Domains are the tenant's domains: full hostnames such as acme.com, or
	// subdomain labels such as acme.
	Domains []string
}

// Repository returns the repository that loads and saves tenants:
// Config.Repository, or the central tenants and domains tables.
func (t *Tenancy) Repository() tenant.Repository {
	t.mu.RLock()
	defer t.mu.RUnlock()

	return t.repo
}

// forget forgets every cached lookup of the tenant with id, after it or its
// domains changed.
func (t *Tenancy) forget(id string) {
	t.resolved.forgetTenant(id)
	if forgetter, ok := t.Repository().(tenant.Forgetter); ok {
		forgetter.Forget(id)
	}
}

// Find returns the tenant with id, with its domains.
func (t *Tenancy) Find(ctx context.Context, id string) (*Tenant, error) {
	return t.Repository().Find(ctx, id)
}

// FindByDomain returns the tenant that owns domain, a full hostname or a
// subdomain label as stored in the domains table.
func (t *Tenancy) FindByDomain(ctx context.Context, domain string) (*Tenant, error) {
	return t.Repository().FindByDomain(ctx, domain)
}

// All returns every tenant except pending ones, ordered by ID.
func (t *Tenancy) All(ctx context.Context) ([]Tenant, error) {
	return t.Select(ctx, nil)
}

// Select returns the tenants whose IDs are in ids, or every tenant except
// pending ones when ids is empty, ordered by ID. An ID that matches no
// tenant is an error.
func (t *Tenancy) Select(ctx context.Context, ids []string) ([]Tenant, error) {
	return t.Repository().Select(ctx, ids)
}

// Domains returns the domains of the tenant with id.
func (t *Tenancy) Domains(ctx context.Context, id string) ([]Domain, error) {
	return t.Repository().Domains(ctx, id)
}

// Create creates a tenant and its domains, then runs the lifecycle:
// create its database, migrate it, and seed it, as Config says. With
// Config.QueueLifecycle, the lifecycle runs in a queued job instead.
func (t *Tenancy) Create(ctx context.Context, nt NewTenant) (*Tenant, error) {
	id := nt.ID
	if id == "" {
		generated, err := t.Config().IDGenerator.NewID(ctx)
		if err != nil {
			return nil, err
		}
		id = generated
	}
	if !tenant.ValidID(id) {
		return nil, &tenant.InvalidIDError{ID: id}
	}
	names, err := tenant.NormalizeDomains(nt.Domains)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	tn := &Tenant{ID: id, CreatedAt: now, UpdatedAt: now}
	if nt.Data != nil {
		tn.Data.V = maps.Clone(nt.Data)
	}
	cctx := tenant.Central(ctx)
	if cfg := t.Config(); cfg.enabled("database") && cfg.CreateDatabase && tn.ManagesDatabase() {
		// Refuse before the tenant exists rather than after.
		if exists, err := t.DatabaseExists(cctx, tn); err != nil {
			return nil, err
		} else if exists {
			target, _, _ := t.Target(cctx, tn)
			return nil, &DatabaseExistsError{Tenant: tn.ID, Database: target.Name}
		}
	}
	if err := event.Dispatch(cctx, TenantCreating{Tenant: tn}); err != nil {
		return nil, err
	}
	if err := t.Repository().Insert(cctx, tn, names); err != nil {
		return nil, err
	}
	t.forget(tn.ID)
	if err := event.Dispatch(cctx, TenantCreated{Tenant: tn}); err != nil {
		return tn, err
	}
	for _, domain := range tn.Domains {
		if err := event.Dispatch(cctx, DomainCreated{Tenant: tn, Domain: domain}); err != nil {
			return tn, err
		}
	}

	if t.Config().QueueLifecycle {
		_, err = queue.Dispatch(cctx, SetUpTenantDatabase{TenantID: tn.ID})

		return tn, err
	}

	return tn, t.SetUpDatabase(cctx, tn)
}

// Update saves the tenant's data.
func (t *Tenancy) Update(ctx context.Context, tn *Tenant) error {
	if err := t.Repository().Update(ctx, tn); err != nil {
		return err
	}
	t.forget(tn.ID)

	return event.Dispatch(tenant.Central(ctx), TenantUpdated{Tenant: tn})
}

// Delete deletes the tenant, its domains, and (unless Config.DeleteDatabase
// is off or the tenant has tenancy_create_database false) its database.
func (t *Tenancy) Delete(ctx context.Context, id string) error {
	tn, err := t.Find(ctx, id)
	if err != nil {
		return err
	}
	cctx := tenant.Central(End(ctx))
	if err := event.Dispatch(cctx, TenantDeleting{Tenant: tn}); err != nil {
		return err
	}
	cfg := t.Config()
	deleteDatabase := cfg.DeleteDatabase && tn.ManagesDatabase() && cfg.enabled("database")
	queued := deleteDatabase && cfg.QueueLifecycle
	if deleteDatabase && !queued {
		if err := t.DeleteDatabase(cctx, tn); err != nil {
			return err
		}
	}
	t.conns.forget(tn.ID)
	if err := t.Repository().Delete(cctx, tn.ID); err != nil {
		return err
	}
	t.forget(tn.ID)
	for _, domain := range tn.Domains {
		if err := event.Dispatch(cctx, DomainDeleted{Tenant: tn, Domain: domain}); err != nil {
			return err
		}
	}
	if err := event.Dispatch(cctx, TenantDeleted{Tenant: tn}); err != nil {
		return err
	}
	if queued {
		_, err = queue.Dispatch(cctx, DeleteTenantDatabase{Tenant: *tn})
	}

	return err
}

// AddDomain adds a domain to the tenant with id.
func (t *Tenancy) AddDomain(ctx context.Context, id, domain string) (Domain, error) {
	name, err := tenant.NormalizeDomain(domain)
	if err != nil {
		return Domain{}, err
	}
	tn, err := t.Find(ctx, id)
	if err != nil {
		return Domain{}, err
	}
	created, err := t.Repository().AddDomain(ctx, tn.ID, name)
	if err != nil {
		return Domain{}, err
	}
	t.forget(tn.ID)

	return created, event.Dispatch(tenant.Central(ctx), DomainCreated{Tenant: tn, Domain: created})
}

// RemoveDomain removes domain from whichever tenant has it.
func (t *Tenancy) RemoveDomain(ctx context.Context, domain string) error {
	name, err := tenant.NormalizeDomain(domain)
	if err != nil {
		return err
	}
	tn, err := t.FindByDomain(ctx, name)
	if err != nil {
		return err
	}
	var removed Domain
	for _, d := range tn.Domains {
		if d.Domain == name {
			removed = d
		}
	}
	if err := t.Repository().RemoveDomain(ctx, name); err != nil {
		return err
	}
	t.forget(tn.ID)

	return event.Dispatch(tenant.Central(ctx), DomainDeleted{Tenant: tn, Domain: removed})
}

// SetUpDatabase runs the lifecycle of a new tenant: create its database,
// migrate it, and seed it, each as Config says.
func (t *Tenancy) SetUpDatabase(ctx context.Context, tn *Tenant) error {
	cfg := t.Config()
	if !cfg.enabled("database") {
		return nil
	}
	if cfg.CreateDatabase && tn.ManagesDatabase() {
		if err := t.CreateDatabase(ctx, tn); err != nil {
			return err
		}
	}
	if cfg.MigrateDatabase {
		if _, err := t.Migrate(ctx, tn, false); err != nil {
			return err
		}
	}
	if cfg.SeedDatabase {
		if err := t.Seed(ctx, tn); err != nil {
			return err
		}
	}

	return nil
}

// CreateDatabase creates the tenant's database.
func (t *Tenancy) CreateDatabase(ctx context.Context, tn *Tenant) error {
	target, manager, err := t.Target(ctx, tn)
	if err != nil {
		return err
	}
	cctx := tenant.Central(ctx)
	exists, err := manager.Exists(cctx, target)
	if err != nil {
		return fmt.Errorf("tenancy: couldn't check tenant %s's database: %w", tn.ID, err)
	}
	if exists {
		return &DatabaseExistsError{Tenant: tn.ID, Database: target.Name}
	}
	if err := event.Dispatch(cctx, CreatingDatabase{Tenant: tn, Database: target.Name}); err != nil {
		return err
	}
	if err := manager.Create(cctx, target); err != nil {
		return fmt.Errorf("tenancy: couldn't create tenant %s's database %s: %w", tn.ID, target.Name, err)
	}

	return event.Dispatch(cctx, DatabaseCreated{Tenant: tn, Database: target.Name})
}

// DatabaseExistsError is returned when a new tenant's database already
// exists. The package never hands a new tenant a database it didn't create,
// since it may hold another tenant's data.
type DatabaseExistsError struct {
	Tenant   string
	Database string
}

func (e *DatabaseExistsError) Error() string {
	return fmt.Sprintf("tenancy: tenant %s's database %s already exists: delete it, or set the tenant's tenancy_create_database to false to use it", e.Tenant, e.Database)
}

// StatusCode makes the error a 409 Conflict.
func (e *DatabaseExistsError) StatusCode() int { return 409 }

// DeleteDatabase deletes the tenant's database and closes its connections.
func (t *Tenancy) DeleteDatabase(ctx context.Context, tn *Tenant) error {
	target, manager, err := t.Target(ctx, tn)
	if err != nil {
		return err
	}
	cctx := tenant.Central(ctx)
	if err := event.Dispatch(cctx, DeletingDatabase{Tenant: tn, Database: target.Name}); err != nil {
		return err
	}
	t.conns.forget(tn.ID)
	if err := manager.Delete(cctx, target); err != nil {
		return fmt.Errorf("tenancy: couldn't delete tenant %s's database %s: %w", tn.ID, target.Name, err)
	}

	return event.Dispatch(cctx, DatabaseDeleted{Tenant: tn, Database: target.Name})
}

// DatabaseExists reports whether the tenant's database exists.
func (t *Tenancy) DatabaseExists(ctx context.Context, tn *Tenant) (bool, error) {
	target, manager, err := t.Target(ctx, tn)
	if err != nil {
		return false, err
	}

	return manager.Exists(tenant.Central(ctx), target)
}

// Migrate runs Config.TenantMigrations on the tenant's database, dropping
// every table first when fresh is true, and returns how many ran.
func (t *Tenancy) Migrate(ctx context.Context, tn *Tenant, fresh bool) (int, error) {
	conn, err := t.Connection(ctx, tn)
	if err != nil {
		return 0, err
	}
	cctx := tenant.Central(ctx)
	if err := event.Dispatch(cctx, MigratingDatabase{Tenant: tn, Fresh: fresh}); err != nil {
		return 0, err
	}
	tctx, err := t.Initialize(ctx, tn)
	if err != nil {
		return 0, err
	}
	migrator := db.Migrator{DB: conn, Migrations: t.Config().TenantMigrations}
	run := migrator.Migrate
	if fresh {
		run = migrator.Fresh
	}
	ran, err := run(tctx)
	if err != nil {
		return ran, fmt.Errorf("tenancy: couldn't migrate tenant %s: %w", tn.ID, err)
	}

	return ran, event.Dispatch(cctx, DatabaseMigrated{Tenant: tn, Ran: ran, Fresh: fresh})
}

// Rollback undoes the last steps batches of tenant migrations on the
// tenant's database, newest first, with the functions in
// Config.TenantRollbacks, and returns how many it undid. It undoes nothing
// when a migration in those batches has no rollback function.
func (t *Tenancy) Rollback(ctx context.Context, tn *Tenant, steps int) (int, error) {
	steps = max(steps, 1)
	conn, err := t.Connection(ctx, tn)
	if err != nil {
		return 0, err
	}
	cctx := tenant.Central(ctx)
	tctx, err := t.Initialize(ctx, tn)
	if err != nil {
		return 0, err
	}
	type record struct {
		ID        int64
		Migration string
		Batch     int
	}
	exists, err := conn.Schema().HasTable(tctx, "migrations")
	if err != nil || !exists {
		return 0, err
	}
	records, err := db.Table("migrations").On(conn).OrderByDesc("batch").OrderByDesc("id").Get[record](tctx)
	if err != nil {
		return 0, err
	}
	var undo []record
	batches := 0
	for i, r := range records {
		if i == 0 || r.Batch != records[i-1].Batch {
			batches++
		}
		if batches > steps {
			break
		}
		undo = append(undo, r)
	}
	rollbacks := t.Config().TenantRollbacks
	for _, r := range undo {
		if rollbacks[r.Migration] == nil {
			return 0, fmt.Errorf("tenancy: the tenant migration %s has no rollback: add it to Config.TenantRollbacks, or use tenants:migrate-fresh", r.Migration)
		}
	}
	if err := event.Dispatch(cctx, RollingBackDatabase{Tenant: tn, Steps: steps}); err != nil {
		return 0, err
	}
	done := 0
	for _, r := range undo {
		err := db.Transaction(tctx, func(ctx context.Context) error {
			if err := rollbacks[r.Migration](ctx); err != nil {
				return err
			}
			_, err := db.Table("migrations").WhereEq("id", r.ID).Delete(ctx)

			return err
		})
		if err != nil {
			return done, fmt.Errorf("tenancy: couldn't roll back %s for tenant %s: %w", r.Migration, tn.ID, err)
		}
		done++
	}

	return done, event.Dispatch(cctx, DatabaseRolledBack{Tenant: tn, RolledBack: done})
}

// MigrationStatus returns the status of Config.TenantMigrations on the
// tenant's database.
func (t *Tenancy) MigrationStatus(ctx context.Context, tn *Tenant) ([]db.MigrationStatus, error) {
	conn, err := t.Connection(ctx, tn)
	if err != nil {
		return nil, err
	}
	tctx, err := t.Initialize(ctx, tn)
	if err != nil {
		return nil, err
	}

	return db.Migrator{DB: conn, Migrations: t.Config().TenantMigrations}.Status(tctx)
}

// Seed runs Config.TenantSeeders (or the ones named) on the tenant's
// database, in one transaction.
func (t *Tenancy) Seed(ctx context.Context, tn *Tenant, names ...string) error {
	seeders := t.Config().TenantSeeders
	if len(names) > 0 {
		seeders = slices.DeleteFunc(slices.Clone(seeders), func(s laravel.Seeder) bool { return !slices.Contains(names, s.Name) })
		if len(seeders) == 0 {
			return fmt.Errorf("tenancy: no tenant seeder is named %s", strings.Join(names, ", "))
		}
	}
	cctx := tenant.Central(ctx)
	if err := event.Dispatch(cctx, SeedingDatabase{Tenant: tn}); err != nil {
		return err
	}
	tctx, err := t.Initialize(ctx, tn)
	if err != nil {
		return err
	}
	err = db.Transaction(tctx, func(ctx context.Context) error {
		for _, seeder := range seeders {
			run := ctx
			if seeder.WithoutEvents {
				run = event.Muted(run)
			}
			if err := seeder.Run(run); err != nil {
				return fmt.Errorf("the seeder %s: %w", cmp.Or(seeder.Name, "(unnamed)"), err)
			}
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("tenancy: couldn't seed tenant %s: %w", tn.ID, err)
	}

	return event.Dispatch(cctx, DatabaseSeeded{Tenant: tn})
}

// errNoApp is returned by features that need the application that Install
// attaches.
var errNoApp = errors.New("tenancy: this needs the application: install the package with tenancy.Install(options) instead of listing tenancy.New in Packages")
