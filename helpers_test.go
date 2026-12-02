package tenancy_test

import (
	"context"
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

func (j RecordNote) Handle(ctx context.Context) error {
	return db.Table("notes").Insert(ctx, db.Values{"body": j.Body})
}

// AwareNote is RecordNote for Laravel's own queue:work.
type AwareNote struct {
	tenancy.TenantAware
	Body string
}

func (j AwareNote) Handle(ctx context.Context) error {
	return db.Table("notes").Insert(ctx, db.Values{"body": j.Body})
}

var tenantMigrations = []db.Migration{
	{Name: "0001_create_notes_table", Run: func(ctx context.Context) error {
		return schema.Create(ctx, "notes", func(table *schema.Blueprint) {
			table.ID()
			table.String("body")
		})
	}},
}

var tenantRollbacks = map[string]func(ctx context.Context) error{
	"0001_create_notes_table": func(ctx context.Context) error { return schema.Drop(ctx, "notes") },
}

var tenantSeeders = []laravel.Seeder{
	{Name: "notes", Run: func(ctx context.Context) error {
		return db.Table("notes").Insert(ctx, db.Values{"body": "seeded"})
	}},
}

// tenantRoutes are the test application's tenant routes. Their handlers
// never mention tenants: the package scopes them.
func tenantRoutes(route *routing.Router, _ *config.Config) {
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

func centralRoutes(route *routing.Router, _ *config.Config) {
	route.Get("/", func(r *web.Request) *web.Response {
		return web.Text("central")
	})
	route.Get("/signup", func(r *web.Request) *web.Response {
		return web.Text("signup")
	})
}

// centralMigrations are the test application's own central migrations: the
// queue's tables.
var centralMigrations = []db.Migration{
	{Name: "0001_01_01_000002_create_jobs_table", Run: queue.CreateTables},
}

// app is a test application with the package installed.
type app struct {
	*laraveltest.Client
	t   *testing.T
	dir string
}

// setup changes a test application.
type setup struct {
	// env adds environment variables.
	env map[string]string
	// options changes the application's options.
	options func(options *laravel.Options)
	// configure changes the package's config.
	configure func(cfg *tenancy.Config)
	// databaseURL is the central database, instead of a SQLite file.
	databaseURL string
}

// newApp builds a test application whose central database is a SQLite file
// in a temporary directory (or the database TENANCY_TEST_DATABASE_URL
// names), migrated.
func newApp(t *testing.T, s setup) *app {
	t.Helper()
	dir := t.TempDir()
	vars := map[string]string{
		"DATABASE_URL":            "sqlite:" + filepath.Join(dir, "central.sqlite"),
		"TENANCY_CENTRAL_DOMAINS": "central.test,localhost",
		"APP_URL":                 "http://central.test",
	}
	if url := cmpOr(s.databaseURL, os.Getenv("TENANCY_TEST_DATABASE_URL")); url != "" {
		vars["DATABASE_URL"] = url
	}
	for k, v := range s.env {
		vars[k] = v
	}
	options := laravel.Options{
		Drivers:    []db.Driver{sqlite.Driver, postgres.Driver, mysql.Driver},
		Migrations: centralMigrations,
		Jobs:       []any{RecordNote{}, AwareNote{}},
	}
	if s.options != nil {
		s.options(&options)
	}
	options = tenancy.Install(options, func(cfg *tenancy.Config) {
		cfg.TenantMigrations = tenantMigrations
		cfg.TenantRollbacks = tenantRollbacks
		cfg.TenantSeeders = tenantSeeders
		cfg.TenantRoutes = tenantRoutes
		cfg.CentralRoutes = centralRoutes
		if s.configure != nil {
			s.configure(cfg)
		}
	})
	client := laraveltest.New(t, options, laraveltest.Env(vars), laraveltest.FakeDisk())
	client.Command("migrate:fresh --force").AssertSuccessful()
	a := &app{Client: client, t: t, dir: dir}
	t.Cleanup(func() { a.dropTenants() })

	return a
}

// dropTenants deletes every tenant, so server databases don't outlive a
// test.
func (a *app) dropTenants() {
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

// tenancy returns the package's service.
func (a *app) tenancy() *tenancy.Tenancy { return tenancy.From(a.Context()) }

// create creates a tenant and fails the test if it can't.
func (a *app) create(id string, domains ...string) *tenancy.Tenant {
	a.t.Helper()
	tenant, err := a.tenancy().Create(a.Context(), tenancy.NewTenant{ID: id, Domains: domains})
	if err != nil {
		a.t.Fatalf("creating tenant %s: %v", id, err)
	}

	return tenant
}

// in returns the test's context initialized in tenant.
func (a *app) in(tenant *tenancy.Tenant) context.Context {
	a.t.Helper()
	ctx, err := tenancy.Initialize(a.Context(), tenant)
	if err != nil {
		a.t.Fatalf("initializing tenant %s: %v", tenant.ID, err)
	}

	return ctx
}

// notes returns the bodies of the notes in ctx's database.
func notes(t *testing.T, ctx context.Context) []string {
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

// recorder collects the names of events in order.
type recorder struct {
	mu    sync.Mutex
	names []string
}

func (r *recorder) add(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.names = append(r.names, name)
}

func (r *recorder) list() []string {
	r.mu.Lock()
	defer r.mu.Unlock()

	return append([]string(nil), r.names...)
}
