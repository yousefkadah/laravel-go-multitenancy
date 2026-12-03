// Package testapp builds the test application that the package's tests
// share: a Laravel Go application with the package installed, tenant
// routes and migrations that never mention tenants, and helpers to create
// tenants and read their notes. It's internal: applications test with
// tenancytest instead.
package testapp

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/db/postgres"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/queue"
	"go.laravel.com/routing"
	"go.laravel.com/schema"
	"go.laravel.com/web"

	tenancy "github.com/yousefkadah/laravel-go-multitenancy"
)

// Note is a row of the notes table that every tenant database has.
type Note struct {
	ID   int64  `json:"id"`
	Body string `json:"body"`
}

// RecordNote is a queued job that writes a note in whichever database its
// context runs on.
type RecordNote struct {
	Body string
}

// Handle writes the note.
func (j RecordNote) Handle(ctx context.Context) error {
	return db.Table("notes").Insert(ctx, db.Values{"body": j.Body})
}

// AwareNote is RecordNote for Laravel's own queue:work.
type AwareNote struct {
	tenancy.TenantAware
	Body string
}

// Handle writes the note.
func (j AwareNote) Handle(ctx context.Context) error {
	return db.Table("notes").Insert(ctx, db.Values{"body": j.Body})
}

// TenantMigrations create the notes table of every tenant database.
var TenantMigrations = []db.Migration{
	{Name: "0001_create_notes_table", Run: func(ctx context.Context) error {
		return schema.Create(ctx, "notes", func(table *schema.Blueprint) {
			table.ID()
			table.String("body")
		})
	}},
}

// TenantRollbacks undo TenantMigrations.
var TenantRollbacks = map[string]func(ctx context.Context) error{
	"0001_create_notes_table": func(ctx context.Context) error { return schema.Drop(ctx, "notes") },
}

// TenantSeeders add a seeded note.
var TenantSeeders = []laravel.Seeder{
	{Name: "notes", Run: func(ctx context.Context) error {
		return db.Table("notes").Insert(ctx, db.Values{"body": "seeded"})
	}},
}

// TenantRoutes are the test application's tenant routes. Their handlers
// never mention tenants: the package scopes them.
func TenantRoutes(route *routing.Router, _ *config.Config) {
	route.Get("/", func(r *web.Request) *web.Response {
		return web.Text("tenant " + tenancy.ID(r))
	})
	route.Get("/notes", func(r *web.Request) *web.Response {
		bodies, err := db.Table("notes").OrderBy("id").Pluck[string](r, "body")
		if err != nil {
			return web.Fail(err)
		}
		return web.Text(strings.Join(bodies, ","))
	})
	route.Post("/notes", func(r *web.Request) *web.Response {
		if err := db.Table("notes").Insert(r, db.Values{"body": r.FormValue("body")}); err != nil {
			return web.Fail(err)
		}
		return web.Text("ok").WithStatus(http.StatusCreated)
	})
	route.Post("/notes/queued", func(r *web.Request) *web.Response {
		if _, err := queue.Dispatch(r, RecordNote{Body: r.FormValue("body")}); err != nil {
			return web.Fail(err)
		}
		return web.Text("queued")
	})
}

// CentralRoutes are the test application's central routes.
func CentralRoutes(route *routing.Router, _ *config.Config) {
	route.Get("/", func(r *web.Request) *web.Response {
		return web.Text("central")
	})
	route.Get("/signup", func(r *web.Request) *web.Response {
		return web.Text("signup")
	})
}

// CentralMigrations are the test application's own central migrations: the
// queue's tables.
var CentralMigrations = []db.Migration{
	{Name: "0001_01_01_000002_create_jobs_table", Run: queue.CreateTables},
}

// App is a test application with the package installed.
type App struct {
	*laraveltest.Client
	// T is the test.
	T *testing.T
	// Dir is the test's temporary directory, which holds the SQLite
	// databases.
	Dir string
}

// Setup changes a test application.
type Setup struct {
	// Env adds environment variables.
	Env map[string]string
	// Options changes the application's options.
	Options func(options *laravel.Options)
	// Configure changes the package's config.
	Configure func(cfg *tenancy.Config)
	// DatabaseURL is the central database, instead of a SQLite file.
	DatabaseURL string
}

// New builds a test application whose central database is a SQLite file
// in a temporary directory (or the database TENANCY_TEST_DATABASE_URL
// names), migrated.
func New(t *testing.T, s Setup) *App {
	t.Helper()
	dir := t.TempDir()
	vars := map[string]string{
		"DATABASE_URL":            "sqlite:" + filepath.Join(dir, "central.sqlite"),
		"TENANCY_CENTRAL_DOMAINS": "central.test,localhost",
		"APP_URL":                 "http://central.test",
	}
	if url := cmpOr(s.DatabaseURL, os.Getenv("TENANCY_TEST_DATABASE_URL")); url != "" {
		vars["DATABASE_URL"] = url
	}
	for k, v := range s.Env {
		vars[k] = v
	}
	options := laravel.Options{
		Drivers:    []db.Driver{sqlite.Driver, postgres.Driver, mysql.Driver},
		Migrations: CentralMigrations,
		Jobs:       []any{RecordNote{}, AwareNote{}},
	}
	if s.Options != nil {
		s.Options(&options)
	}
	options = tenancy.Install(options, func(cfg *tenancy.Config) {
		cfg.TenantMigrations = TenantMigrations
		cfg.TenantRollbacks = TenantRollbacks
		cfg.TenantSeeders = TenantSeeders
		cfg.TenantRoutes = TenantRoutes
		cfg.CentralRoutes = CentralRoutes
		if s.Configure != nil {
			s.Configure(cfg)
		}
	})
	client := laraveltest.New(t, options, laraveltest.Env(vars), laraveltest.FakeDisk())
	client.Command("migrate:fresh --force").AssertSuccessful()
	a := &App{Client: client, T: t, Dir: dir}
	t.Cleanup(func() { a.dropTenants() })

	return a
}

// dropTenants deletes every tenant, so server databases don't outlive a
// test.
func (a *App) dropTenants() {
	defer func() { _ = recover() }()
	// The test's context is canceled by now.
	ctx := context.WithoutCancel(a.Context())
	t := tenancy.From(ctx)
	all, _ := t.All(ctx)
	pending, _ := t.Pending(ctx)
	for _, tenant := range append(all, pending...) {
		_ = t.Delete(ctx, tenant.ID)
	}
}

// Tenancy returns the package's service.
func (a *App) Tenancy() *tenancy.Tenancy { return tenancy.From(a.Context()) }

// Create creates a tenant and fails the test if it can't.
func (a *App) Create(id string, domains ...string) *tenancy.Tenant {
	a.T.Helper()
	tenant, err := a.Tenancy().Create(a.Context(), tenancy.NewTenant{ID: id, Domains: domains})
	if err != nil {
		a.T.Fatalf("creating tenant %s: %v", id, err)
	}

	return tenant
}

// In returns the test's context initialized in tenant.
func (a *App) In(tenant *tenancy.Tenant) context.Context {
	a.T.Helper()
	ctx, err := tenancy.Initialize(a.Context(), tenant)
	if err != nil {
		a.T.Fatalf("initializing tenant %s: %v", tenant.ID, err)
	}

	return ctx
}

// Notes returns the bodies of the notes in ctx's database.
func Notes(t *testing.T, ctx context.Context) []string {
	t.Helper()
	bodies, err := db.Table("notes").OrderBy("id").Pluck[string](ctx, "body")
	if err != nil {
		t.Fatalf("reading notes: %v", err)
	}

	return bodies
}

func cmpOr(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}

	return ""
}

// Recorder collects the names of events in order.
type Recorder struct {
	mu    sync.Mutex
	names []string
}

// Add records name.
func (r *Recorder) Add(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.names = append(r.names, name)
}

// List returns the names recorded so far.
func (r *Recorder) List() []string {
	r.mu.Lock()
	defer r.mu.Unlock()

	return append([]string(nil), r.names...)
}

// Listen returns a listener that records the name of each event of type E.
func Listen[E any](r *Recorder) laravel.Listener {
	return laravel.Listen(func(ctx context.Context, e E) error {
		r.Add(strings.TrimPrefix(fmt.Sprintf("%T", e), "events."))
		return nil
	})
}

// Must returns v, or panics with err.
func Must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}

	return v
}
