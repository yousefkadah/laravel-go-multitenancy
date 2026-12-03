package lifecycle_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"go.laravel.com/db"

	tenancy "github.com/yousefkadah/laravel-go-multitenancy"
	"github.com/yousefkadah/laravel-go-multitenancy/internal/testapp"
	"github.com/yousefkadah/laravel-go-multitenancy/lifecycle"
	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

func TestStepsAndModesParse(t *testing.T) {
	if s, err := lifecycle.ParseStep("seed_database"); err != nil || s != lifecycle.SeedDatabase {
		t.Fatalf("ParseStep = %q, %v", s, err)
	}
	if _, err := lifecycle.ParseStep("backup"); err == nil {
		t.Fatal("ParseStep accepted backup")
	}
	if m, err := lifecycle.ParseExecutionMode(""); err != nil || m != lifecycle.Sync {
		t.Fatalf("the default mode is %q, %v", m, err)
	}
	if lifecycle.ModeOf(true) != lifecycle.Queued {
		t.Fatal("ModeOf(true) isn't queued")
	}
}

// step is a job of a step of its own that records where it ran.
type step struct {
	name string
	ran  *[]string
}

func (s step) Step() lifecycle.Step { return lifecycle.Step(s.name) }

func (s step) Run(_ context.Context, t *tenant.Tenant) error {
	*s.ran = append(*s.ran, s.name+":"+t.ID)
	return nil
}

func TestBuildReplacesBuiltInStepsAndAppendsCustomOnes(t *testing.T) {
	var ran []string
	jobs := lifecycle.Registry{
		lifecycle.CreateDatabase:  step{"create_database", &ran},
		lifecycle.MigrateDatabase: step{"migrate_database", &ran},
	}
	pipeline := jobs.Build(
		[]lifecycle.Step{lifecycle.CreateDatabase, lifecycle.MigrateDatabase},
		[]lifecycle.Job{step{"billing", &ran}, step{"migrate_database", &ran}},
	)
	if got := pipeline.Steps(); !slices.Equal(got, []lifecycle.Step{"create_database", "migrate_database", "billing"}) {
		t.Fatalf("the pipeline's steps are %v", got)
	}
	if err := pipeline.Run(context.Background(), &tenant.Tenant{ID: "acme"}); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(ran, []string{"create_database:acme", "migrate_database:acme", "billing:acme"}) {
		t.Fatalf("ran %v", ran)
	}
}

// welcome is a set-up job that writes a note in the new tenant's database.
type welcome struct{}

func (welcome) Step() lifecycle.Step { return "welcome" }

func (welcome) Run(ctx context.Context, t *tenant.Tenant) error {
	return tenancy.Run(ctx, t, func(ctx context.Context) error {
		return db.Table("notes").Insert(ctx, db.Values{"body": "welcome " + t.ID})
	})
}

// failing is a delete job that refuses to delete.
type failing struct{}

func (failing) Step() lifecycle.Step { return "archive" }

func (failing) Run(context.Context, *tenant.Tenant) error { return errors.New("archive is down") }

func TestExtraJobsRunInTheTenantsPipelines(t *testing.T) {
	a := testapp.New(t, testapp.Setup{Configure: func(cfg *tenancy.Config) {
		cfg.ExtraSetUpJobs = []lifecycle.Job{welcome{}}
		cfg.ExtraDeleteJobs = []lifecycle.Job{failing{}}
	}})
	acme := a.Create("acme", "acme.test")
	if got := testapp.Notes(t, a.In(acme)); !slices.Equal(got, []string{"welcome acme"}) {
		t.Fatalf("acme's notes are %v", got)
	}
	err := a.Tenancy().Delete(a.Context(), "acme")
	if err == nil || err.Error() != "the archive step: archive is down" {
		t.Fatalf("deleting gave %v", err)
	}
	if _, err := a.Tenancy().Find(a.Context(), "acme"); err != nil {
		t.Fatalf("a failed tear-down deleted the tenant: %v", err)
	}
	// Clean up by hand, since the tear-down pipeline can't.
	if err := a.Tenancy().DeleteDatabase(a.Context(), acme); err != nil {
		t.Fatal(err)
	}
	if err := a.Tenancy().Repository().Delete(a.Context(), "acme"); err != nil {
		t.Fatal(err)
	}
}
