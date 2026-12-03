package singledb_test

import (
	"context"
	"errors"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"
	"go.laravel.com/validation"

	"github.com/yousefkadah/laravel-go-multitenancy/internal/testapp"
	"github.com/yousefkadah/laravel-go-multitenancy/singledb"
)

// Project is a single-database model: every tenant's projects share one
// table.
type Project struct {
	ID int64 `json:"id"`
	singledb.BelongsToTenant
	Name string `json:"name"`
}

// Task belongs to a tenant through its project.
type Task struct {
	ID        int64  `json:"id"`
	ProjectID int64  `json:"project_id"`
	Title     string `json:"title"`
}

func singleDatabaseApp(t *testing.T) *testapp.App {
	return testapp.New(t, testapp.Setup{
		Env: map[string]string{"TENANCY_BOOTSTRAPPERS": "cache,filesystem,queue"},
		Options: func(options *laravel.Options) {
			options.Migrations = append(options.Migrations, db.Migration{Name: "0002_create_projects_table", Run: func(ctx context.Context) error {
				err := schema.Create(ctx, "projects", func(table *schema.Blueprint) {
					table.ID()
					table.String("tenant_id").Index()
					table.String("name")
				})
				if err != nil {
					return err
				}
				return schema.Create(ctx, "tasks", func(table *schema.Blueprint) {
					table.ID()
					table.BigInteger("project_id")
					table.String("title")
				})
			}})
		},
	})
}

func TestBelongsToTenantFillsAndGuardsTenantID(t *testing.T) {
	a := singleDatabaseApp(t)
	acme := a.In(a.Create("acme", "acme.test"))
	globex := a.In(a.Create("globex", "globex.test"))

	rocket := Project{Name: "Rocket"}
	if err := model.Create(acme, &rocket); err != nil {
		t.Fatal(err)
	}
	if rocket.TenantID != "acme" {
		t.Fatalf("tenant_id is %q", rocket.TenantID)
	}
	if err := model.Create(globex, &Project{Name: "Anvil"}); err != nil {
		t.Fatal(err)
	}

	mine, err := singledb.Query[Project](acme).Get(acme)
	if err != nil || len(mine) != 1 || mine[0].Name != "Rocket" {
		t.Fatalf("acme sees %v, %v", mine, err)
	}
	if _, err := singledb.Find[Project](globex, rocket.ID); err == nil {
		t.Fatal("globex found acme's project")
	}
	if err := model.Update(globex, &rocket, db.Values{"name": "Stolen"}); !errors.Is(err, singledb.ErrOtherTenant) {
		t.Fatalf("globex updated acme's project: %v", err)
	}
	if err := model.Delete(globex, &rocket); !errors.Is(err, singledb.ErrOtherTenant) {
		t.Fatalf("globex deleted acme's project: %v", err)
	}
	if err := model.Update(acme, &rocket, db.Values{"tenant_id": "globex"}); !errors.Is(err, singledb.ErrOtherTenant) {
		t.Fatalf("acme moved its project to globex: %v", err)
	}
	if err := model.Update(acme, &rocket, db.Values{"name": "Rocket 2"}); err != nil {
		t.Fatal(err)
	}
	// Outside a tenant, Query sees every row.
	all, err := singledb.Query[Project](a.Context()).Get(a.Context())
	if err != nil || len(all) != 2 {
		t.Fatalf("central sees %d projects: %v", len(all), err)
	}
}

func TestScopeThroughLimitsChildRowsToTheTenantsParents(t *testing.T) {
	a := singleDatabaseApp(t)
	acme := a.In(a.Create("acme", "acme.test"))
	globex := a.In(a.Create("globex", "globex.test"))

	rocket, anvil := Project{Name: "Rocket"}, Project{Name: "Anvil"}
	if err := model.Create(acme, &rocket); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(globex, &anvil); err != nil {
		t.Fatal(err)
	}
	for _, task := range []Task{{ProjectID: rocket.ID, Title: "launch"}, {ProjectID: anvil.ID, Title: "drop"}} {
		if err := model.Create(a.Context(), &task); err != nil {
			t.Fatal(err)
		}
	}

	tasks, err := model.Query[Task]().Scope(singledb.ScopeThrough[Task](acme, "project_id", "projects")).Get(acme)
	if err != nil || len(tasks) != 1 || tasks[0].Title != "launch" {
		t.Fatalf("acme sees tasks %v, %v", tasks, err)
	}
}

func TestUniqueAndExistsAreTenantScoped(t *testing.T) {
	a := singleDatabaseApp(t)
	acme := a.In(a.Create("acme", "acme.test"))
	globex := a.In(a.Create("globex", "globex.test"))
	rocket := Project{Name: "Rocket"}
	if err := model.Create(acme, &rocket); err != nil {
		t.Fatal(err)
	}
	name := validation.Field{Path: "name", Value: "Rocket", Present: true}

	if err := singledb.Unique[Project]("name").Validate(acme, name); err == nil {
		t.Fatal("acme may reuse its own project's name")
	}
	if err := singledb.Unique[Project]("name").Validate(globex, name); err != nil {
		t.Fatalf("globex may not use a name acme uses: %v", err)
	}
	id := validation.Field{Path: "project_id", Value: rocket.ID, Present: true}
	if err := singledb.Exists[Project]("id").Validate(acme, id); err != nil {
		t.Fatalf("acme's project doesn't exist for acme: %v", err)
	}
	if err := singledb.Exists[Project]("id").Validate(globex, id); err == nil {
		t.Fatal("globex may reference acme's project")
	}
}
