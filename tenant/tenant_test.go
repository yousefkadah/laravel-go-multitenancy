package tenant_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"

	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

func TestValidIDAndNormalizeDomain(t *testing.T) {
	for id, want := range map[string]bool{"acme": true, "acme_2-b": true, "": false, "a b": false, "../x": false} {
		if got := tenant.ValidID(id); got != want {
			t.Errorf("ValidID(%q) = %v", id, got)
		}
	}
	if got, err := tenant.NormalizeDomain(" Acme.COM. "); err != nil || got != "acme.com" {
		t.Errorf("NormalizeDomain = %q, %v", got, err)
	}
	if _, err := tenant.NormalizeDomain("acme.com/evil"); err == nil {
		t.Error("NormalizeDomain accepted a path")
	}
}

func TestStatus(t *testing.T) {
	var tn tenant.Tenant
	if tn.Status() != tenant.Active {
		t.Errorf("a new tenant is %s", tn.Status())
	}
	tn.Set(tenant.DataPending, "2026-12-04T00:00:00Z")
	if tn.Status() != tenant.Pending {
		t.Errorf("a pending tenant is %s", tn.Status())
	}
	tn.Set(tenant.DataMaintenance, map[string]any{})
	if tn.Status() != tenant.Maintenance {
		t.Errorf("a tenant in maintenance is %s", tn.Status())
	}
	if s, err := tenant.ParseStatus("pending"); err != nil || s != tenant.Pending || !s.Valid() {
		t.Errorf("ParseStatus = %q, %v", s, err)
	}
	if _, err := tenant.ParseStatus("gone"); err == nil {
		t.Error("ParseStatus accepted gone")
	}
}

func TestNotFoundErrorIsErrNotFound(t *testing.T) {
	var err error = &tenant.NotFoundError{By: "id", Value: "x"}
	if !errors.Is(err, tenant.ErrNotFound) {
		t.Error("a *NotFoundError isn't ErrNotFound")
	}
}

func TestContextRemembersTheCurrentTenant(t *testing.T) {
	ctx := context.Background()
	if tenant.Initialized(ctx) || tenant.ID(ctx) != "" {
		t.Fatal("a background context runs in a tenant")
	}
	central, err := db.Open(db.Config{URL: "sqlite::memory:"}, sqlite.Driver)
	if err != nil {
		t.Fatal(err)
	}
	defer central.Close()
	acme := &tenant.Tenant{ID: "acme"}
	in := tenant.WithCurrent(ctx, acme, central)
	if tenant.CentralDB(in) != central {
		t.Fatal("the context forgot the central database")
	}
	if got := tenant.MustCurrent(in); got != acme {
		t.Fatalf("Current = %v", got)
	}
	if tenant.Initialized(tenant.WithoutCurrent(in)) {
		t.Fatal("WithoutCurrent kept the tenant")
	}
	defer func() {
		if r := recover(); r != tenant.ErrNotInitialized {
			t.Fatalf("MustCurrent outside a tenant panicked with %v", r)
		}
	}()
	tenant.MustCurrent(ctx)
}

// countingRepository counts the lookups that reach it.
type countingRepository struct {
	tenant.Repository
	finds int
}

func (r *countingRepository) Find(_ context.Context, id string) (*tenant.Tenant, error) {
	r.finds++

	return &tenant.Tenant{ID: id}, nil
}

func TestCachedRepositoryRemembersUntilForgotten(t *testing.T) {
	inner := &countingRepository{}
	repo := tenant.Cached(inner, time.Minute)
	ctx := context.Background()
	for range 3 {
		if _, err := repo.Find(ctx, "acme"); err != nil {
			t.Fatal(err)
		}
	}
	if inner.finds != 1 {
		t.Fatalf("the repository was asked %d times", inner.finds)
	}
	repo.Forget("acme")
	_, _ = repo.Find(ctx, "acme")
	if inner.finds != 2 {
		t.Fatalf("Forget didn't forget: %d lookups", inner.finds)
	}
}

func TestUUIDv7GeneratesValidIDs(t *testing.T) {
	id, err := tenant.UUIDv7{}.NewID(context.Background())
	if err != nil || !tenant.ValidID(id) || len(id) != 36 {
		t.Fatalf("UUIDv7 = %q, %v", id, err)
	}
}
