package tenancy_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/schema"

	tenancy "github.com/yousefkadah/laravel-go-multitenancy"
)

// addNote is an ordinary application command that knows nothing about
// tenants.
type addNote struct{}

func (*addNote) Name() string        { return "notes:add" }
func (*addNote) Description() string { return "Add a note" }
func (*addNote) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "BODY", Required: true}}
}

func (*addNote) Run(ctx context.Context, c *console.Console) error {
	return db.Table("notes").Insert(ctx, db.Values{"body": c.Args[0]})
}

func listen[E any](r *recorder) laravel.Listener {
	return laravel.Listen(func(ctx context.Context, e E) error {
		r.add(strings.TrimPrefix(fmt.Sprintf("%T", e), "tenancy."))
		return nil
	})
}

func TestCreatingAndDeletingATenantRunsTheLifecycleAndItsEvents(t *testing.T) {
	events := &recorder{}
	a := newApp(t, setup{
		env: map[string]string{"TENANCY_SEED_DATABASE": "true"},
		options: func(options *laravel.Options) {
			options.Listeners = []laravel.Listener{
				listen[tenancy.TenantCreating](events), listen[tenancy.TenantCreated](events),
				listen[tenancy.DomainCreated](events), listen[tenancy.CreatingDatabase](events),
				listen[tenancy.DatabaseCreated](events), listen[tenancy.MigratingDatabase](events),
				listen[tenancy.DatabaseMigrated](events), listen[tenancy.SeedingDatabase](events),
				listen[tenancy.DatabaseSeeded](events), listen[tenancy.TenantDeleting](events),
				listen[tenancy.DeletingDatabase](events), listen[tenancy.DatabaseDeleted](events),
				listen[tenancy.DomainDeleted](events), listen[tenancy.TenantDeleted](events),
				listen[tenancy.TenantUpdated](events),
			}
		},
	})
	acme := a.create("acme", "acme.test")
	if got := notes(t, a.in(acme)); !slices.Equal(got, []string{"seeded"}) {
		t.Fatalf("the seeders didn't run: %v", got)
	}
	acme.Set("plan", "pro")
	if err := a.tenancy().Update(a.Context(), acme); err != nil {
		t.Fatal(err)
	}
	if err := a.tenancy().Delete(a.Context(), "acme"); err != nil {
		t.Fatal(err)
	}

	want := []string{
		"TenantCreating", "TenantCreated", "DomainCreated",
		"CreatingDatabase", "DatabaseCreated", "MigratingDatabase", "DatabaseMigrated",
		"SeedingDatabase", "DatabaseSeeded", "TenantUpdated",
		"TenantDeleting", "DeletingDatabase", "DatabaseDeleted", "DomainDeleted", "TenantDeleted",
	}
	if got := events.list(); !slices.Equal(got, want) {
		t.Fatalf("events:\n got %v\nwant %v", got, want)
	}
}

func TestTenantDataAndDatabaseOverrides(t *testing.T) {
	a := newApp(t, setup{})
	tenant, err := a.tenancy().Create(a.Context(), tenancy.NewTenant{
		Data:    map[string]any{"plan": "pro", "seats": 5, tenancy.DataDBName: "custom_acme"},
		Domains: []string{"Acme.Test"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(tenant.ID) != 36 {
		t.Fatalf("the generated ID %q isn't a UUID", tenant.ID)
	}
	found, err := a.tenancy().FindByDomain(a.Context(), "acme.test")
	if err != nil {
		t.Fatal(err)
	}
	if found.String("plan") != "pro" || tenancy.Setting(a.in(found), "seats", 0) != 5 {
		t.Fatalf("the tenant's data is %v", found.Data.V)
	}
	if tenancy.Setting(a.Context(), "seats", 1) != 1 {
		t.Fatal("Setting outside a tenant didn't fall back")
	}
	if os.Getenv("TENANCY_TEST_DATABASE_URL") == "" {
		if _, err := os.Stat(filepath.Join(a.dir, "custom_acme")); err != nil {
			t.Fatalf("tenancy_db_name was ignored: %v", err)
		}
	}

	if _, err := a.tenancy().Create(a.Context(), tenancy.NewTenant{ID: "../evil"}); err == nil {
		t.Fatal("a tenant ID with a path was accepted")
	}
	if _, err := a.tenancy().Create(a.Context(), tenancy.NewTenant{ID: "x", Data: map[string]any{tenancy.DataDBName: "x; drop table tenants"}}); err == nil {
		t.Fatal("a database name with SQL was accepted")
	}
	// tenancy_create_database false: the database is managed elsewhere, so
	// the package neither creates nor deletes it.
	if os.Getenv("TENANCY_TEST_DATABASE_URL") != "" {
		return // A server has no database for it.
	}
	// A new tenant never gets a database that already exists.
	if err := os.WriteFile(filepath.Join(a.dir, "tenantdup.sqlite"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = a.tenancy().Create(a.Context(), tenancy.NewTenant{ID: "dup"})
	if _, ok := errors.AsType[*tenancy.DatabaseExistsError](err); !ok {
		t.Fatalf("creating a tenant over an existing database: %v", err)
	}
	if _, err := a.tenancy().Find(a.Context(), "dup"); err == nil {
		t.Fatal("the tenant was created anyway")
	}

	external := must(a.tenancy().Create(a.Context(), tenancy.NewTenant{ID: "external", Data: map[string]any{tenancy.DataCreateDatabase: false}}))
	if err := a.tenancy().Delete(a.Context(), external.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(a.dir, "tenantexternal.sqlite")); err != nil {
		t.Fatalf("deleting the tenant deleted a database the package doesn't manage: %v", err)
	}
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}

	return v
}

func TestQueuedLifecycle(t *testing.T) {
	a := newApp(t, setup{env: map[string]string{"TENANCY_QUEUE_LIFECYCLE": "true", "QUEUE_CONNECTION": "database"}})
	acme := a.create("acme", "acme.test")
	if exists, _ := a.tenancy().DatabaseExists(a.Context(), acme); exists {
		t.Fatal("the database was created before the queued job ran")
	}
	a.Command("tenants:queue-work --stop-when-empty").AssertSuccessful()
	if got := notes(t, a.in(acme)); len(got) != 0 {
		t.Fatalf("notes: %v", got)
	}
	if err := a.tenancy().Delete(a.Context(), "acme"); err != nil {
		t.Fatal(err)
	}
	if exists, _ := a.tenancy().DatabaseExists(a.Context(), acme); !exists {
		t.Fatal("the database was deleted before the queued job ran")
	}
	a.Command("tenants:queue-work --stop-when-empty").AssertSuccessful()
	if exists, _ := a.tenancy().DatabaseExists(a.Context(), acme); exists {
		t.Fatal("the queued job didn't delete the database")
	}
}

func TestTenantCommands(t *testing.T) {
	a := newApp(t, setup{options: func(options *laravel.Options) {
		options.Commands = []laravel.Command{&addNote{}}
	}})

	a.Command(`tenants:create acme --domain=acme.test,acme.example --data='{"plan":"pro"}'`).AssertSuccessful().AssertErrorOutputContains("Created tenant acme")
	a.Command("tenants:create globex --domain=globex.test").AssertSuccessful()
	acme := must(a.tenancy().Find(a.Context(), "acme"))
	if acme.String("plan") != "pro" || len(acme.Domains) != 2 {
		t.Fatalf("tenants:create made %+v", acme)
	}
	a.Command("tenants:list").AssertSuccessful().AssertOutputContains("acme.example").AssertOutputContains("globex")

	a.Command("tenants:domains acme --add=acme.org").AssertSuccessful()
	a.Command("tenants:domains").AssertSuccessful().AssertOutputContains("acme.org")
	a.Command("tenants:domains globex --remove=acme.org").AssertFailed()
	a.Command("tenants:domains --remove=acme.org").AssertSuccessful()
	a.Get("http://acme.org/").AssertNotFound()

	a.Command("tenants:run notes:add hello").AssertSuccessful()
	a.Command("tenants:run --tenants=globex notes:add only-globex").AssertSuccessful()
	if got := notes(t, a.in(acme)); !slices.Equal(got, []string{"hello"}) {
		t.Fatalf("acme's notes are %v", got)
	}
	a.Get("http://globex.test/notes").AssertOK().AssertSee("hello,only-globex")

	a.Command("tenants:seed --tenants=acme").AssertSuccessful().AssertErrorOutputContains("seeded")
	a.Command("tenants:seed --class=nothing").AssertFailed().AssertErrorOutputContains("no tenant seeder")
	a.Command("tenants:seed --class=nothing --skip-failing").AssertFailed().AssertErrorOutputContains("2 of 2 tenants failed")

	a.Command("tenants:rollback --tenants=acme").AssertSuccessful().AssertErrorOutputContains("rolled back 1 migration")
	if exists, _ := schema.HasTable(a.in(acme), "notes"); exists {
		t.Fatal("tenants:rollback left the notes table")
	}
	a.Command("tenants:migrate").AssertSuccessful().AssertErrorOutputContains("acme: ran 1 migration")
	a.Command("tenants:migrate-fresh --parallel=2 --seed").AssertSuccessful()
	if got := notes(t, a.in(acme)); !slices.Equal(got, []string{"seeded"}) {
		t.Fatalf("after migrate-fresh --seed acme's notes are %v", got)
	}
	a.Command("tenants:migrate --tenants=nobody").AssertFailed()

	a.Command("tenants:delete globex").AssertSuccessful().AssertErrorOutputContains("Nothing was deleted")
	a.Command("tenants:delete globex --force").AssertSuccessful()
	if _, err := a.tenancy().Find(a.Context(), "globex"); err == nil {
		t.Fatal("tenants:delete --force didn't delete")
	}
}

func TestPendingTenants(t *testing.T) {
	events := &recorder{}
	a := newApp(t, setup{options: func(options *laravel.Options) {
		options.Listeners = []laravel.Listener{listen[tenancy.PendingTenantCreated](events), listen[tenancy.PendingTenantPulled](events)}
	}})

	a.Command("tenants:pending-create --count=2").AssertSuccessful().AssertErrorOutputContains("Created 2 pending tenants")
	a.Command("tenants:pending-create --count=2").AssertSuccessful().AssertErrorOutputContains("already 2")
	if all, _ := a.tenancy().All(a.Context()); len(all) != 0 {
		t.Fatalf("All lists pending tenants: %v", all)
	}
	a.Command("tenants:list --pending").AssertSuccessful().AssertOutputContains("pending")

	pulled, err := a.tenancy().PullPending(a.Context(), tenancy.NewTenant{Domains: []string{"acme.test"}, Data: map[string]any{"name": "Acme"}})
	if err != nil {
		t.Fatal(err)
	}
	if pulled.Pending() || pulled.String("name") != "Acme" {
		t.Fatalf("pulled %+v", pulled)
	}
	a.Get("http://acme.test/notes").AssertOK()
	if all, _ := a.tenancy().All(a.Context()); len(all) != 1 {
		t.Fatalf("after pulling, All lists %d tenants", len(all))
	}

	a.Command("tenants:pending-clear").AssertSuccessful().AssertErrorOutputContains("Deleted 1 pending tenant")
	if pending, _ := a.tenancy().Pending(a.Context()); len(pending) != 0 {
		t.Fatalf("%d pending tenants are left", len(pending))
	}
	// With no pending tenant left, PullPending creates one.
	if _, err := a.tenancy().PullPending(a.Context(), tenancy.NewTenant{Domains: []string{"globex.test"}}); err != nil {
		t.Fatal(err)
	}
	a.Get("http://globex.test/").AssertOK()
	if got := events.list(); !slices.Equal(got, []string{"PendingTenantCreated", "PendingTenantCreated", "PendingTenantPulled"}) {
		t.Fatalf("events: %v", got)
	}
}

func TestInstallCreatesTheTenantFiles(t *testing.T) {
	a := newApp(t, setup{})
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/shop\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".env.example"), []byte("APP_NAME=Shop\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)

	a.Command("tenancy:install").AssertSuccessful().AssertErrorOutputContains("example.com/shop/database/migrations/tenant")
	for _, file := range []string{"routes/tenant.go", "database/migrations/tenant/migrations.go"} {
		if _, err := os.Stat(file); err != nil {
			t.Fatalf("%s wasn't created: %v", file, err)
		}
	}
	env, _ := os.ReadFile(".env.example")
	if !strings.Contains(string(env), "TENANCY_CENTRAL_DOMAINS=") {
		t.Fatal(".env.example has no TENANCY_* settings")
	}
	a.Command("tenancy:install").AssertSuccessful().AssertErrorOutputContains("already exists")
}
