package tenancy_test

import (
	"context"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/queue"
	"go.laravel.com/schema"
	"go.laravel.com/storage"

	tenancy "github.com/yousefkadah/laravel-go-multitenancy"
	"github.com/yousefkadah/laravel-go-multitenancy/internal/testapp"
)

func TestDatabaseWritesInOneTenantAreInvisibleToOthersAndCentral(t *testing.T) {
	a := testapp.New(t, testapp.Setup{})
	a.Create("acme", "acme.test")
	a.Create("globex", "globex.test")

	a.Post("http://acme.test/notes", url.Values{"body": {"from acme"}}).AssertCreated()
	a.Post("http://globex.test/notes", url.Values{"body": {"from globex"}}).AssertCreated()

	a.Get("http://acme.test/notes").AssertOK().AssertSee("from acme").AssertDontSee("from globex")
	a.Get("http://globex.test/notes").AssertOK().AssertSee("from globex").AssertDontSee("from acme")

	// The same handler code, run in code, sees the same databases.
	acme, _ := a.Tenancy().Find(a.Context(), "acme")
	if got := testapp.Notes(t, a.In(acme)); !slices.Equal(got, []string{"from acme"}) {
		t.Fatalf("acme's notes are %v", got)
	}
	// The central database has no notes table at all.
	central := a.Context()
	if exists, err := schema.HasTable(central, "notes"); err != nil || exists {
		t.Fatalf("the central database has a notes table: %v, %v", exists, err)
	}
	// Central reads from inside a tenant reach the central database.
	if found, err := db.Table("tenants").Count(tenancy.Central(a.In(acme))); err != nil || found != 2 {
		t.Fatalf("tenancy.Central saw %d tenants: %v", found, err)
	}
}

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

func TestCacheKeysDontCollideBetweenTenants(t *testing.T) {
	a := testapp.New(t, testapp.Setup{})
	acme := a.In(a.Create("acme", "acme.test"))
	globex := a.In(a.Create("globex", "globex.test"))
	central := a.Context()

	for ctx, value := range map[context.Context]string{acme: "acme", globex: "globex", central: "central"} {
		if err := cache.Put(ctx, "plan", value, time.Hour); err != nil {
			t.Fatal(err)
		}
	}
	for ctx, want := range map[context.Context]string{acme: "acme", globex: "globex", central: "central"} {
		got, ok, err := cache.Get[string](ctx, "plan")
		if err != nil || !ok || got != want {
			t.Fatalf("cache.Get = %q, %v, %v; want %q", got, ok, err, want)
		}
	}

	// Flushing in a tenant forgets only that tenant's values.
	if err := cache.Flush(acme); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := cache.Get[string](acme, "plan"); ok {
		t.Fatal("acme's value survived acme's flush")
	}
	for _, ctx := range []context.Context{globex, central} {
		if _, ok, _ := cache.Get[string](ctx, "plan"); !ok {
			t.Fatal("acme's flush forgot another tenant's value")
		}
	}
	if key := tenancy.CacheKey(globex, "plan"); key != "tenant_globex_plan" {
		t.Fatalf("CacheKey = %q", key)
	}
}

func TestFilesLandInPerTenantDirectories(t *testing.T) {
	a := testapp.New(t, testapp.Setup{})
	acme := a.In(a.Create("acme", "acme.test"))
	globex := a.In(a.Create("globex", "globex.test"))

	if err := tenancy.Storage(acme).Put(acme, "logo.txt", []byte("acme")); err != nil {
		t.Fatal(err)
	}
	if err := tenancy.Storage(globex).Put(globex, "logo.txt", []byte("globex")); err != nil {
		t.Fatal(err)
	}
	disk := storage.From(a.Context())
	for path, want := range map[string]string{"tenantacme/logo.txt": "acme", "tenantglobex/logo.txt": "globex"} {
		got, err := disk.Get(a.Context(), path)
		if err != nil || string(got) != want {
			t.Fatalf("%s holds %q, %v; want %q", path, got, err, want)
		}
	}
	if exists, _ := disk.Exists(a.Context(), "logo.txt"); exists {
		t.Fatal("a tenant's file landed in the disk's root")
	}
	// A tenant can't climb out of its directory.
	if err := tenancy.Storage(acme).Put(acme, "../tenantglobex/logo.txt", []byte("hacked")); err != nil {
		t.Fatal(err)
	}
	if got, _ := disk.Get(a.Context(), "tenantglobex/logo.txt"); string(got) != "globex" {
		t.Fatal("acme overwrote globex's file")
	}
	var listed []string
	for path, err := range tenancy.Storage(acme).AllFiles(acme, "") {
		if err != nil {
			t.Fatal(err)
		}
		listed = append(listed, path)
	}
	slices.Sort(listed)
	if !slices.Equal(listed, []string{"logo.txt", "tenantglobex/logo.txt"}) {
		t.Fatalf("acme's files are %v", listed)
	}
}

func TestAJobDispatchedInATenantRunsInThatTenantOnTheSyncQueue(t *testing.T) {
	a := testapp.New(t, testapp.Setup{})
	acme := a.Create("acme", "acme.test")
	a.Create("globex", "globex.test")

	a.Post("http://acme.test/notes/queued", url.Values{"body": {"queued in acme"}}).AssertOK()

	if got := testapp.Notes(t, a.In(acme)); !slices.Equal(got, []string{"queued in acme"}) {
		t.Fatalf("acme's notes are %v", got)
	}
	a.Get("http://globex.test/notes").AssertOK().AssertDontSee("queued in acme")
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

func TestTenantAwareJobsRunInTheirTenantOnLaravelsWorker(t *testing.T) {
	a := testapp.New(t, testapp.Setup{Env: map[string]string{"QUEUE_CONNECTION": "database"}})
	acme := a.Create("acme", "acme.test")

	if _, err := queue.Dispatch(a.In(acme), testapp.AwareNote{Body: "aware"}); err != nil {
		t.Fatal(err)
	}
	a.Command("queue:work --stop-when-empty").AssertSuccessful()

	if got := testapp.Notes(t, a.In(acme)); !slices.Equal(got, []string{"aware"}) {
		t.Fatalf("acme's notes are %v", got)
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
