package lifecycle_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"

	tenancy "github.com/yousefkadah/laravel-go-multitenancy"
	"github.com/yousefkadah/laravel-go-multitenancy/internal/testapp"
)

func TestCreatingAndDeletingATenantRunsTheLifecycleAndItsEvents(t *testing.T) {
	events := &testapp.Recorder{}
	a := testapp.New(t, testapp.Setup{
		Env: map[string]string{"TENANCY_SEED_DATABASE": "true"},
		Options: func(options *laravel.Options) {
			options.Listeners = []laravel.Listener{
				testapp.Listen[tenancy.TenantCreating](events), testapp.Listen[tenancy.TenantCreated](events),
				testapp.Listen[tenancy.DomainCreated](events), testapp.Listen[tenancy.CreatingDatabase](events),
				testapp.Listen[tenancy.DatabaseCreated](events), testapp.Listen[tenancy.MigratingDatabase](events),
				testapp.Listen[tenancy.DatabaseMigrated](events), testapp.Listen[tenancy.SeedingDatabase](events),
				testapp.Listen[tenancy.DatabaseSeeded](events), testapp.Listen[tenancy.TenantDeleting](events),
				testapp.Listen[tenancy.DeletingDatabase](events), testapp.Listen[tenancy.DatabaseDeleted](events),
				testapp.Listen[tenancy.DomainDeleted](events), testapp.Listen[tenancy.TenantDeleted](events),
				testapp.Listen[tenancy.TenantUpdated](events),
			}
		},
	})
	acme := a.Create("acme", "acme.test")
	if got := testapp.Notes(t, a.In(acme)); !slices.Equal(got, []string{"seeded"}) {
		t.Fatalf("the seeders didn't run: %v", got)
	}
	acme.Set("plan", "pro")
	if err := a.Tenancy().Update(a.Context(), acme); err != nil {
		t.Fatal(err)
	}
	if err := a.Tenancy().Delete(a.Context(), "acme"); err != nil {
		t.Fatal(err)
	}

	want := []string{
		"TenantCreating", "TenantCreated", "DomainCreated",
		"CreatingDatabase", "DatabaseCreated", "MigratingDatabase", "DatabaseMigrated",
		"SeedingDatabase", "DatabaseSeeded", "TenantUpdated",
		"TenantDeleting", "DeletingDatabase", "DatabaseDeleted", "DomainDeleted", "TenantDeleted",
	}
	if got := events.List(); !slices.Equal(got, want) {
		t.Fatalf("events:\n got %v\nwant %v", got, want)
	}
}

func TestTenantDataAndDatabaseOverrides(t *testing.T) {
	a := testapp.New(t, testapp.Setup{})
	tenant, err := a.Tenancy().Create(a.Context(), tenancy.NewTenant{
		Data:    map[string]any{"plan": "pro", "seats": 5, tenancy.DataDBName: "custom_acme"},
		Domains: []string{"Acme.Test"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(tenant.ID) != 36 {
		t.Fatalf("the generated ID %q isn't a UUID", tenant.ID)
	}
	found, err := a.Tenancy().FindByDomain(a.Context(), "acme.test")
	if err != nil {
		t.Fatal(err)
	}
	if found.String("plan") != "pro" || tenancy.Setting(a.In(found), "seats", 0) != 5 {
		t.Fatalf("the tenant's data is %v", found.Data.V)
	}
	if tenancy.Setting(a.Context(), "seats", 1) != 1 {
		t.Fatal("Setting outside a tenant didn't fall back")
	}
	if os.Getenv("TENANCY_TEST_DATABASE_URL") == "" {
		if _, err := os.Stat(filepath.Join(a.Dir, "custom_acme")); err != nil {
			t.Fatalf("tenancy_db_name was ignored: %v", err)
		}
	}

	if _, err := a.Tenancy().Create(a.Context(), tenancy.NewTenant{ID: "../evil"}); err == nil {
		t.Fatal("a tenant ID with a path was accepted")
	}
	if _, err := a.Tenancy().Create(a.Context(), tenancy.NewTenant{ID: "x", Data: map[string]any{tenancy.DataDBName: "x; drop table tenants"}}); err == nil {
		t.Fatal("a database name with SQL was accepted")
	}
	// tenancy_create_database false: the database is managed elsewhere, so
	// the package neither creates nor deletes it.
	if os.Getenv("TENANCY_TEST_DATABASE_URL") != "" {
		return // A server has no database for it.
	}
	// A new tenant never gets a database that already exists.
	if err := os.WriteFile(filepath.Join(a.Dir, "tenantdup.sqlite"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = a.Tenancy().Create(a.Context(), tenancy.NewTenant{ID: "dup"})
	if _, ok := errors.AsType[*tenancy.DatabaseExistsError](err); !ok {
		t.Fatalf("creating a tenant over an existing database: %v", err)
	}
	if _, err := a.Tenancy().Find(a.Context(), "dup"); err == nil {
		t.Fatal("the tenant was created anyway")
	}

	external := testapp.Must(a.Tenancy().Create(a.Context(), tenancy.NewTenant{ID: "external", Data: map[string]any{tenancy.DataCreateDatabase: false}}))
	if err := a.Tenancy().Delete(a.Context(), external.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(a.Dir, "tenantexternal.sqlite")); err != nil {
		t.Fatalf("deleting the tenant deleted a database the package doesn't manage: %v", err)
	}
}

func TestQueuedLifecycle(t *testing.T) {
	a := testapp.New(t, testapp.Setup{Env: map[string]string{"TENANCY_QUEUE_LIFECYCLE": "true", "QUEUE_CONNECTION": "database"}})
	acme := a.Create("acme", "acme.test")
	if exists, _ := a.Tenancy().DatabaseExists(a.Context(), acme); exists {
		t.Fatal("the database was created before the queued job ran")
	}
	a.Command("tenants:queue-work --stop-when-empty").AssertSuccessful()
	if got := testapp.Notes(t, a.In(acme)); len(got) != 0 {
		t.Fatalf("notes: %v", got)
	}
	if err := a.Tenancy().Delete(a.Context(), "acme"); err != nil {
		t.Fatal(err)
	}
	if exists, _ := a.Tenancy().DatabaseExists(a.Context(), acme); !exists {
		t.Fatal("the database was deleted before the queued job ran")
	}
	a.Command("tenants:queue-work --stop-when-empty").AssertSuccessful()
	if exists, _ := a.Tenancy().DatabaseExists(a.Context(), acme); exists {
		t.Fatal("the queued job didn't delete the database")
	}
}

func TestDeletingATenantDropsItsDatabase(t *testing.T) {
	a := testapp.New(t, testapp.Setup{})
	a.Create("acme", "acme.test")
	file := filepath.Join(a.Dir, "tenantacme.sqlite")
	if os.Getenv("TENANCY_TEST_DATABASE_URL") == "" {
		if _, err := os.Stat(file); err != nil {
			t.Fatalf("the tenant's database file wasn't created: %v", err)
		}
	}
	if err := a.Tenancy().Delete(a.Context(), "acme"); err != nil {
		t.Fatal(err)
	}
	if os.Getenv("TENANCY_TEST_DATABASE_URL") == "" {
		if _, err := os.Stat(file); !os.IsNotExist(err) {
			t.Fatalf("the tenant's database file is still there: %v", err)
		}
	}
	a.Get("http://acme.test/").AssertNotFound()
	if count, _ := db.Table("domains").Count(a.Context()); count != 0 {
		t.Fatalf("%d domains are left", count)
	}
}
