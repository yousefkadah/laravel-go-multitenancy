package tenancy_test

import (
	"context"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/schema"

	tenancy "github.com/yousefkadah/laravel-go-multitenancy"
	"github.com/yousefkadah/laravel-go-multitenancy/internal/testapp"
)

func TestRunForEachAndEndRestoreTheCentralDatabase(t *testing.T) {
	a := testapp.New(t, testapp.Setup{})
	a.Create("acme", "acme.test")
	a.Create("globex", "globex.test")

	var seen []string
	err := tenancy.RunForEach(a.Context(), nil, func(ctx context.Context, tenant *tenancy.Tenant) error {
		seen = append(seen, tenant.ID)
		return db.Table("notes").Insert(ctx, db.Values{"body": "hi " + tenant.ID})
	})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(seen, []string{"acme", "globex"}) {
		t.Fatalf("RunForEach ran for %v", seen)
	}
	globex, _ := a.Tenancy().Find(a.Context(), "globex")
	ctx := a.In(globex)
	if got := testapp.Notes(t, ctx); !slices.Equal(got, []string{"hi globex"}) {
		t.Fatalf("globex's notes are %v", got)
	}
	ended := tenancy.End(ctx)
	if tenancy.Initialized(ended) {
		t.Fatal("End left the tenant initialized")
	}
	if exists, _ := schema.HasTable(ended, "notes"); exists {
		t.Fatal("End didn't restore the central database")
	}
}

func TestTenantsQueueWorkRunsEachJobInItsTenant(t *testing.T) {
	a := testapp.New(t, testapp.Setup{Env: map[string]string{"QUEUE_CONNECTION": "database"}})
	acme := a.Create("acme", "acme.test")
	globex := a.Create("globex", "globex.test")

	a.Post("http://acme.test/notes/queued", url.Values{"body": {"for acme"}}).AssertOK()
	a.Post("http://globex.test/notes/queued", url.Values{"body": {"for globex"}}).AssertOK()
	if got := testapp.Notes(t, a.In(acme)); len(got) != 0 {
		t.Fatalf("the job ran before a worker took it: %v", got)
	}

	a.Command("tenants:queue-work --stop-when-empty").AssertSuccessful()

	if got := testapp.Notes(t, a.In(acme)); !slices.Equal(got, []string{"for acme"}) {
		t.Fatalf("acme's notes are %v", got)
	}
	if got := testapp.Notes(t, a.In(globex)); !slices.Equal(got, []string{"for globex"}) {
		t.Fatalf("globex's notes are %v", got)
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
