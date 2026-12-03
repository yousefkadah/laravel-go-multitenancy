package commands_test

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/schema"

	"github.com/yousefkadah/laravel-go-multitenancy/internal/testapp"
	"net/url"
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

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}

	return v
}

func TestTenantCommands(t *testing.T) {
	a := testapp.New(t, testapp.Setup{Options: func(options *laravel.Options) {
		options.Commands = []laravel.Command{&addNote{}}
	}})

	a.Command(`tenants:create acme --domain=acme.test,acme.example --data='{"plan":"pro"}'`).AssertSuccessful().AssertErrorOutputContains("Created tenant acme")
	a.Command("tenants:create globex --domain=globex.test").AssertSuccessful()
	acme := testapp.Must(a.Tenancy().Find(a.Context(), "acme"))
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
	if got := testapp.Notes(t, a.In(acme)); !slices.Equal(got, []string{"hello"}) {
		t.Fatalf("acme's notes are %v", got)
	}
	a.Get("http://globex.test/notes").AssertOK().AssertSee("hello,only-globex")

	a.Command("tenants:seed --tenants=acme").AssertSuccessful().AssertErrorOutputContains("seeded")
	a.Command("tenants:seed --class=nothing").AssertFailed().AssertErrorOutputContains("no tenant seeder")
	a.Command("tenants:seed --class=nothing --skip-failing").AssertFailed().AssertErrorOutputContains("2 of 2 tenants failed")

	a.Command("tenants:rollback --tenants=acme").AssertSuccessful().AssertErrorOutputContains("rolled back 1 migration")
	if exists, _ := schema.HasTable(a.In(acme), "notes"); exists {
		t.Fatal("tenants:rollback left the notes table")
	}
	a.Command("tenants:migrate").AssertSuccessful().AssertErrorOutputContains("acme: ran 1 migration")
	a.Command("tenants:migrate-fresh --parallel=2 --seed").AssertSuccessful()
	if got := testapp.Notes(t, a.In(acme)); !slices.Equal(got, []string{"seeded"}) {
		t.Fatalf("after migrate-fresh --seed acme's notes are %v", got)
	}
	a.Command("tenants:migrate --tenants=nobody").AssertFailed()

	a.Command("tenants:delete globex").AssertSuccessful().AssertErrorOutputContains("Nothing was deleted")
	a.Command("tenants:delete globex --force").AssertSuccessful()
	if _, err := a.Tenancy().Find(a.Context(), "globex"); err == nil {
		t.Fatal("tenants:delete --force didn't delete")
	}
}

func TestInstallCreatesTheTenantFiles(t *testing.T) {
	a := testapp.New(t, testapp.Setup{})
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
