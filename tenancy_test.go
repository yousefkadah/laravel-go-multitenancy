package tenancy_test

import (
	"context"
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
