package tenancy

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"
	"uuid"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/queue"
)

// NewTenant describes a tenant to create with [Tenancy.Create].
type NewTenant struct {
	// ID is the tenant's ID, such as acme. When empty, Create generates a
	// UUIDv7.
	ID string
	// Data holds custom attributes, and reserved tenancy_ keys such as
	// tenancy_db_name.
	Data map[string]any
	// Domains are the tenant's domains: full hostnames such as acme.com, or
	// subdomain labels such as acme.
	Domains []string
}

// NotFoundError is returned when no tenant matches. It renders as a 404.
type NotFoundError struct {
	// By says what was looked up, such as id or domain.
	By string
	// Value is the value that matched no tenant.
	Value string
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("tenancy: no tenant has the %s %q", e.By, e.Value)
}

// StatusCode makes a missing tenant a 404.
func (e *NotFoundError) StatusCode() int { return 404 }

var validDomain = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)*$`)

// normalizeDomain lowercases domain and checks that it's a hostname or a
// subdomain label.
func normalizeDomain(domain string) (string, error) {
	domain = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(domain)), ".")
	if len(domain) > 253 || !validDomain.MatchString(domain) {
		return "", fmt.Errorf("tenancy: %q isn't a domain: use a hostname such as acme.com or a subdomain such as acme", domain)
	}

	return domain, nil
}

// centralCtx returns ctx bound to the central database.
func centralCtx(ctx context.Context) context.Context {
	return centralDB(ctx).Context(ctx)
}

func tenants() *db.Query { return db.Table("tenants") }

func domains() *db.Query { return db.Table("domains") }

// Find returns the tenant with id, with its domains.
func (t *Tenancy) Find(ctx context.Context, id string) (*Tenant, error) {
	ctx = centralCtx(ctx)
	found, err := tenants().WhereEq("id", id).Get[Tenant](ctx)
	if err != nil {
		return nil, err
	}
	if len(found) == 0 {
		return nil, &NotFoundError{By: "id", Value: id}
	}
	tenant := &found[0]
	tenant.Domains, err = t.Domains(ctx, tenant.ID)

	return tenant, err
}

// FindByDomain returns the tenant that owns domain, a full hostname or a
// subdomain label as stored in the domains table.
func (t *Tenancy) FindByDomain(ctx context.Context, domain string) (*Tenant, error) {
	domain = strings.ToLower(domain)
	ctx = centralCtx(ctx)
	ids, err := domains().WhereEq("domain", domain).Pluck[string](ctx, "tenant_id")
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return nil, &NotFoundError{By: "domain", Value: domain}
	}

	return t.Find(ctx, ids[0])
}

// All returns every tenant except pending ones, ordered by ID.
func (t *Tenancy) All(ctx context.Context) ([]Tenant, error) {
	return t.Select(ctx, nil)
}

// Select returns the tenants whose IDs are in ids, or every tenant except
// pending ones when ids is empty, ordered by ID. An ID that matches no
// tenant is an error.
func (t *Tenancy) Select(ctx context.Context, ids []string) ([]Tenant, error) {
	ctx = centralCtx(ctx)
	query := tenants().OrderBy("id")
	if len(ids) > 0 {
		query = query.WhereIn("id", ids)
	} else {
		query = query.WhereJSONDoesntContainKey("data->" + DataPending)
	}
	found, err := query.Get[Tenant](ctx)
	if err != nil {
		return nil, err
	}
	if len(ids) > 0 {
		for _, id := range ids {
			if !slices.ContainsFunc(found, func(tenant Tenant) bool { return tenant.ID == id }) {
				return nil, &NotFoundError{By: "id", Value: id}
			}
		}

	}

	return found, nil
}

// Pending reports whether the tenant is a pending tenant that no one has
// claimed yet.
func (t *Tenant) Pending() bool {
	_, ok := t.Get(DataPending)

	return ok
}

// Domains returns the domains of the tenant with id.
func (t *Tenancy) Domains(ctx context.Context, id string) ([]Domain, error) {
	return domains().WhereEq("tenant_id", id).OrderBy("id").Get[Domain](centralCtx(ctx))
}

// Create creates a tenant and its domains, then runs the lifecycle:
// create its database, migrate it, and seed it, as Config says. With
// Config.QueueLifecycle, the lifecycle runs in a queued job instead.
func (t *Tenancy) Create(ctx context.Context, nt NewTenant) (*Tenant, error) {
	id := nt.ID
	if id == "" {
		id = uuid.NewV7().String()
	}
	if !ValidID(id) {
		return nil, &InvalidIDError{ID: id}
	}
	names := make([]string, 0, len(nt.Domains))
	for _, domain := range nt.Domains {
		normalized, err := normalizeDomain(domain)
		if err != nil {
			return nil, err
		}
		names = append(names, normalized)
	}

	now := time.Now().UTC()
	tenant := &Tenant{ID: id, CreatedAt: now, UpdatedAt: now}
	if nt.Data != nil {
		tenant.Data.V = maps.Clone(nt.Data)
	}
	cctx := centralCtx(ctx)
	if cfg := t.Config(); cfg.enabled("database") && cfg.CreateDatabase && t.managesDatabase(tenant) {
		// Refuse before the tenant exists rather than after.
		if exists, err := t.DatabaseExists(cctx, tenant); err != nil {
			return nil, err
		} else if exists {
			target, _, _ := t.Target(cctx, tenant)
			return nil, &DatabaseExistsError{Tenant: tenant.ID, Database: target.Name}
		}
	}
	if err := event.Dispatch(cctx, TenantCreating{Tenant: tenant}); err != nil {
		return nil, err
	}
	err := db.Transaction(cctx, func(ctx context.Context) error {
		if err := tenants().Insert(ctx, db.Values{"id": tenant.ID, "data": tenant.Data, "created_at": now, "updated_at": now}); err != nil {
			return err
		}
		for _, name := range names {
			domain, err := insertDomain(ctx, tenant.ID, name, now)
			if err != nil {
				return err
			}
			tenant.Domains = append(tenant.Domains, domain)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}
	t.resolved.forgetTenant(tenant.ID)
	if err := event.Dispatch(cctx, TenantCreated{Tenant: tenant}); err != nil {
		return tenant, err
	}
	for _, domain := range tenant.Domains {
		if err := event.Dispatch(cctx, DomainCreated{Tenant: tenant, Domain: domain}); err != nil {
			return tenant, err
		}
	}

	if t.Config().QueueLifecycle {
		_, err = queue.Dispatch(cctx, SetUpTenantDatabase{TenantID: tenant.ID})

		return tenant, err
	}

	return tenant, t.SetUpDatabase(cctx, tenant)
}

func insertDomain(ctx context.Context, tenantID, name string, now time.Time) (Domain, error) {
	domain := Domain{Domain: name, TenantID: tenantID, CreatedAt: now, UpdatedAt: now}
	id, err := domains().InsertGetID(ctx, db.Values{"domain": name, "tenant_id": tenantID, "created_at": now, "updated_at": now})
	domain.ID = id

	return domain, err
}

// Update saves the tenant's data.
func (t *Tenancy) Update(ctx context.Context, tenant *Tenant) error {
	tenant.UpdatedAt = time.Now().UTC()
	affected, err := tenants().WhereEq("id", tenant.ID).Update(centralCtx(ctx), db.Values{"data": tenant.Data, "updated_at": tenant.UpdatedAt})
	if err != nil {
		return err
	}
	if affected == 0 {
		return &NotFoundError{By: "id", Value: tenant.ID}
	}
	t.resolved.forgetTenant(tenant.ID)

	return event.Dispatch(centralCtx(ctx), TenantUpdated{Tenant: tenant})
}

// Delete deletes the tenant, its domains, and (unless Config.DeleteDatabase
// is off or the tenant has tenancy_create_database false) its database.
func (t *Tenancy) Delete(ctx context.Context, id string) error {
	tenant, err := t.Find(ctx, id)
	if err != nil {
		return err
	}
	cctx := centralCtx(End(ctx))
	if err := event.Dispatch(cctx, TenantDeleting{Tenant: tenant}); err != nil {
		return err
	}
	deleteDatabase := t.Config().DeleteDatabase && t.managesDatabase(tenant) && t.Config().enabled("database")
	queued := deleteDatabase && t.Config().QueueLifecycle
	if deleteDatabase && !queued {
		if err := t.DeleteDatabase(cctx, tenant); err != nil {
			return err
		}
	}
	t.conns.forget(tenant.ID)
	err = db.Transaction(cctx, func(ctx context.Context) error {
		if _, err := domains().WhereEq("tenant_id", tenant.ID).Delete(ctx); err != nil {
			return err
		}
		_, err := tenants().WhereEq("id", tenant.ID).Delete(ctx)

		return err
	})
	if err != nil {
		return err
	}
	t.resolved.forgetTenant(tenant.ID)
	for _, domain := range tenant.Domains {
		if err := event.Dispatch(cctx, DomainDeleted{Tenant: tenant, Domain: domain}); err != nil {
			return err
		}
	}
	if err := event.Dispatch(cctx, TenantDeleted{Tenant: tenant}); err != nil {
		return err
	}
	if queued {
		_, err = queue.Dispatch(cctx, DeleteTenantDatabase{Tenant: *tenant})
	}

	return err
}

// AddDomain adds a domain to the tenant with id.
func (t *Tenancy) AddDomain(ctx context.Context, id, domain string) (Domain, error) {
	name, err := normalizeDomain(domain)
	if err != nil {
		return Domain{}, err
	}
	tenant, err := t.Find(ctx, id)
	if err != nil {
		return Domain{}, err
	}
	created, err := insertDomain(centralCtx(ctx), tenant.ID, name, time.Now().UTC())
	if err != nil {
		return Domain{}, err
	}
	t.resolved.forgetTenant(tenant.ID)

	return created, event.Dispatch(centralCtx(ctx), DomainCreated{Tenant: tenant, Domain: created})
}

// RemoveDomain removes domain from whichever tenant has it.
func (t *Tenancy) RemoveDomain(ctx context.Context, domain string) error {
	name, err := normalizeDomain(domain)
	if err != nil {
		return err
	}
	tenant, err := t.FindByDomain(ctx, name)
	if err != nil {
		return err
	}
	var removed Domain
	for _, d := range tenant.Domains {
		if d.Domain == name {
			removed = d
		}
	}
	if _, err := domains().WhereEq("domain", name).Delete(centralCtx(ctx)); err != nil {
		return err
	}
	t.resolved.forgetTenant(tenant.ID)

	return event.Dispatch(centralCtx(ctx), DomainDeleted{Tenant: tenant, Domain: removed})
}

// managesDatabase reports whether the package creates and deletes the
// tenant's database.
func (t *Tenancy) managesDatabase(tenant *Tenant) bool {
	create, set := tenant.Bool(DataCreateDatabase)

	return !set || create
}

// SetUpDatabase runs the lifecycle of a new tenant: create its database,
// migrate it, and seed it, each as Config says.
func (t *Tenancy) SetUpDatabase(ctx context.Context, tenant *Tenant) error {
	cfg := t.Config()
	if !cfg.enabled("database") {
		return nil
	}
	if cfg.CreateDatabase && t.managesDatabase(tenant) {
		if err := t.CreateDatabase(ctx, tenant); err != nil {
			return err
		}
	}
	if cfg.MigrateDatabase {
		if _, err := t.Migrate(ctx, tenant, false); err != nil {
			return err
		}
	}
	if cfg.SeedDatabase {
		if err := t.Seed(ctx, tenant); err != nil {
			return err
		}
	}

	return nil
}

// CreateDatabase creates the tenant's database.
func (t *Tenancy) CreateDatabase(ctx context.Context, tenant *Tenant) error {
	target, manager, err := t.Target(ctx, tenant)
	if err != nil {
		return err
	}
	cctx := centralCtx(ctx)
	exists, err := manager.Exists(cctx, target)
	if err != nil {
		return fmt.Errorf("tenancy: couldn't check tenant %s's database: %w", tenant.ID, err)
	}
	if exists {
		return &DatabaseExistsError{Tenant: tenant.ID, Database: target.Name}
	}
	if err := event.Dispatch(cctx, CreatingDatabase{Tenant: tenant, Database: target.Name}); err != nil {
		return err
	}
	if err := manager.Create(cctx, target); err != nil {
		return fmt.Errorf("tenancy: couldn't create tenant %s's database %s: %w", tenant.ID, target.Name, err)
	}

	return event.Dispatch(cctx, DatabaseCreated{Tenant: tenant, Database: target.Name})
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
func (t *Tenancy) DeleteDatabase(ctx context.Context, tenant *Tenant) error {
	target, manager, err := t.Target(ctx, tenant)
	if err != nil {
		return err
	}
	cctx := centralCtx(ctx)
	if err := event.Dispatch(cctx, DeletingDatabase{Tenant: tenant, Database: target.Name}); err != nil {
		return err
	}
	t.conns.forget(tenant.ID)
	if err := manager.Delete(cctx, target); err != nil {
		return fmt.Errorf("tenancy: couldn't delete tenant %s's database %s: %w", tenant.ID, target.Name, err)
	}

	return event.Dispatch(cctx, DatabaseDeleted{Tenant: tenant, Database: target.Name})
}

// DatabaseExists reports whether the tenant's database exists.
func (t *Tenancy) DatabaseExists(ctx context.Context, tenant *Tenant) (bool, error) {
	target, manager, err := t.Target(ctx, tenant)
	if err != nil {
		return false, err
	}

	return manager.Exists(centralCtx(ctx), target)
}

// Migrate runs Config.TenantMigrations on the tenant's database, dropping
// every table first when fresh is true, and returns how many ran.
func (t *Tenancy) Migrate(ctx context.Context, tenant *Tenant, fresh bool) (int, error) {
	conn, err := t.Connection(ctx, tenant)
	if err != nil {
		return 0, err
	}
	cctx := centralCtx(ctx)
	if err := event.Dispatch(cctx, MigratingDatabase{Tenant: tenant, Fresh: fresh}); err != nil {
		return 0, err
	}
	tctx, err := t.Initialize(ctx, tenant)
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
		return ran, fmt.Errorf("tenancy: couldn't migrate tenant %s: %w", tenant.ID, err)
	}

	return ran, event.Dispatch(cctx, DatabaseMigrated{Tenant: tenant, Ran: ran, Fresh: fresh})
}

// Rollback undoes the last steps batches of tenant migrations on the
// tenant's database, newest first, with the functions in
// Config.TenantRollbacks, and returns how many it undid. It undoes nothing
// when a migration in those batches has no rollback function.
func (t *Tenancy) Rollback(ctx context.Context, tenant *Tenant, steps int) (int, error) {
	steps = max(steps, 1)
	conn, err := t.Connection(ctx, tenant)
	if err != nil {
		return 0, err
	}
	cctx := centralCtx(ctx)
	tctx, err := t.Initialize(ctx, tenant)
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
	if err := event.Dispatch(cctx, RollingBackDatabase{Tenant: tenant, Steps: steps}); err != nil {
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
			return done, fmt.Errorf("tenancy: couldn't roll back %s for tenant %s: %w", r.Migration, tenant.ID, err)
		}
		done++
	}

	return done, event.Dispatch(cctx, DatabaseRolledBack{Tenant: tenant, RolledBack: done})
}

// MigrationStatus returns the status of Config.TenantMigrations on the
// tenant's database.
func (t *Tenancy) MigrationStatus(ctx context.Context, tenant *Tenant) ([]db.MigrationStatus, error) {
	conn, err := t.Connection(ctx, tenant)
	if err != nil {
		return nil, err
	}
	tctx, err := t.Initialize(ctx, tenant)
	if err != nil {
		return nil, err
	}

	return db.Migrator{DB: conn, Migrations: t.Config().TenantMigrations}.Status(tctx)
}

// Seed runs Config.TenantSeeders (or the ones named) on the tenant's
// database, in one transaction.
func (t *Tenancy) Seed(ctx context.Context, tenant *Tenant, names ...string) error {
	seeders := t.Config().TenantSeeders
	if len(names) > 0 {
		seeders = slices.DeleteFunc(slices.Clone(seeders), func(s laravel.Seeder) bool { return !slices.Contains(names, s.Name) })
		if len(seeders) == 0 {
			return fmt.Errorf("tenancy: no tenant seeder is named %s", strings.Join(names, ", "))
		}
	}
	cctx := centralCtx(ctx)
	if err := event.Dispatch(cctx, SeedingDatabase{Tenant: tenant}); err != nil {
		return err
	}
	tctx, err := t.Initialize(ctx, tenant)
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
		return fmt.Errorf("tenancy: couldn't seed tenant %s: %w", tenant.ID, err)
	}

	return event.Dispatch(cctx, DatabaseSeeded{Tenant: tenant})
}

// errNoApp is returned by features that need the application that Install
// attaches.
var errNoApp = errors.New("tenancy: this needs the application: install the package with tenancy.Install(options) instead of listing tenancy.New in Packages")
