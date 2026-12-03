package database_test

import (
	"net/url"
	"os"
	"slices"
	"testing"

	"go.laravel.com/db"

	tenancy "github.com/yousefkadah/laravel-go-multitenancy"
	"github.com/yousefkadah/laravel-go-multitenancy/internal/testapp"
)

// The integration tests run the package against real database servers.
// Each is skipped unless its environment variable names a central
// database, which the tests empty:
//
//	TENANCY_TEST_POSTGRES_URL=postgres://postgres:secret@127.0.0.1:54330/central?sslmode=disable
//	TENANCY_TEST_MYSQL_URL=mysql://root:secret@127.0.0.1:33070/central

func TestPostgresDatabasePerTenant(t *testing.T) {
	integration(t, os.Getenv("TENANCY_TEST_POSTGRES_URL"), nil)
}

func TestPostgresSchemaPerTenant(t *testing.T) {
	integration(t, os.Getenv("TENANCY_TEST_POSTGRES_URL"), map[string]string{"TENANCY_POSTGRES_MODE": "schema"})
}

func TestMySQLDatabasePerTenant(t *testing.T) {
	integration(t, os.Getenv("TENANCY_TEST_MYSQL_URL"), nil)
}

func integration(t *testing.T, databaseURL string, env map[string]string) {
	if databaseURL == "" {
		t.Skip("set TENANCY_TEST_POSTGRES_URL or TENANCY_TEST_MYSQL_URL to run the integration tests")
	}
	vars := map[string]string{"QUEUE_CONNECTION": "database"}
	for k, v := range env {
		vars[k] = v
	}
	a := testapp.New(t, testapp.Setup{DatabaseURL: databaseURL, Env: vars})
	acme := a.Create("acme", "acme.test")
	globex := a.Create("globex", "globex.test")
	t3 := a.Tenancy()

	for _, tenant := range []*tenancy.Tenant{acme, globex} {
		if exists, err := t3.DatabaseExists(a.Context(), tenant); err != nil || !exists {
			t.Fatalf("tenant %s has no database: %v", tenant.ID, err)
		}
	}

	// Writes are isolated.
	a.Post("http://acme.test/notes", url.Values{"body": {"from acme"}}).AssertCreated()
	a.Post("http://globex.test/notes", url.Values{"body": {"from globex"}}).AssertCreated()
	a.Get("http://acme.test/notes").AssertOK().AssertSee("from acme").AssertDontSee("from globex")
	if got := testapp.Notes(t, a.In(globex)); !slices.Equal(got, []string{"from globex"}) {
		t.Fatalf("globex's notes are %v", got)
	}
	if exists, _ := db.From(a.Context()).Schema().HasTable(a.Context(), "notes"); exists {
		t.Fatal("the central database has a notes table")
	}

	// Queued jobs run in their tenant.
	a.Post("http://acme.test/notes/queued", url.Values{"body": {"queued"}}).AssertOK()
	a.Command("tenants:queue-work --stop-when-empty").AssertSuccessful()
	if got := testapp.Notes(t, a.In(acme)); !slices.Equal(got, []string{"from acme", "queued"}) {
		t.Fatalf("acme's notes are %v", got)
	}

	// Commands.
	a.Command("tenants:rollback").AssertSuccessful()
	a.Command("tenants:migrate --parallel=2").AssertSuccessful().AssertErrorOutputContains("ran 1 migration")
	a.Command("tenants:seed --tenants=acme").AssertSuccessful()
	if got := testapp.Notes(t, a.In(acme)); !slices.Equal(got, []string{"seeded"}) {
		t.Fatalf("after rollback, migrate, and seed acme's notes are %v", got)
	}
	a.Command("tenants:migrate-fresh --tenants=globex").AssertSuccessful()

	// Deleting drops the database.
	if err := t3.Delete(a.Context(), "acme"); err != nil {
		t.Fatal(err)
	}
	if exists, err := t3.DatabaseExists(a.Context(), acme); err != nil || exists {
		t.Fatalf("acme's database is still there: %v", err)
	}
	a.Get("http://acme.test/").AssertNotFound()
	a.Get("http://globex.test/").AssertOK()
}
