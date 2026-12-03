package bootstrapper_test

import (
	"context"
	"slices"
	"testing"

	"github.com/yousefkadah/laravel-go-multitenancy/bootstrapper"
	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

func TestKindsParse(t *testing.T) {
	kinds, err := bootstrapper.ParseKinds(" database, Cache ,,queue")
	if err != nil || !slices.Equal(kinds, []bootstrapper.Kind{bootstrapper.Database, bootstrapper.Cache, bootstrapper.Queue}) {
		t.Fatalf("ParseKinds = %v, %v", kinds, err)
	}
	if _, err := bootstrapper.ParseKinds("database,mailer"); err == nil {
		t.Fatal("ParseKinds accepted mailer")
	}
	if bootstrapper.Kind("search").Valid() {
		t.Fatal("a kind of your own is a built-in kind")
	}
}

// search is a bootstrapper of a kind of its own.
type search struct{}

func (search) Kind() bootstrapper.Kind { return "search" }

func (search) Bootstrap(ctx context.Context, t *tenant.Tenant) (context.Context, error) {
	return bootstrapper.WithValue(ctx, "search", "idx_"+t.ID), nil
}

func TestRegistrySelectsInOrderWithTheAlwaysOnKinds(t *testing.T) {
	registry := bootstrapper.Registry{
		bootstrapper.Queue:   bootstrapper.QueueBootstrapper{},
		bootstrapper.Cache:   bootstrapper.CacheBootstrapper{Prefix: "t_%tenant%_"},
		bootstrapper.Log:     bootstrapper.LogBootstrapper{},
		bootstrapper.Session: bootstrapper.SessionBootstrapper{},
	}
	var got []bootstrapper.Kind
	for _, b := range registry.Select([]bootstrapper.Kind{bootstrapper.Queue, bootstrapper.Cache}) {
		got = append(got, b.Kind())
	}
	want := []bootstrapper.Kind{bootstrapper.Cache, bootstrapper.Queue, bootstrapper.Session, bootstrapper.Log}
	if !slices.Equal(got, want) {
		t.Fatalf("Select = %v, want %v", got, want)
	}
}

func TestValuesBelongToTheTenantTheyRanFor(t *testing.T) {
	acme := &tenant.Tenant{ID: "acme"}
	ctx := tenant.WithCurrent(context.Background(), acme, nil)
	ctx, err := bootstrapper.Run(ctx, acme, []bootstrapper.Bootstrapper{bootstrapper.CacheBootstrapper{Prefix: "t_%tenant%_"}, search{}})
	if err != nil {
		t.Fatal(err)
	}
	if got := bootstrapper.CacheKey(ctx, "k"); got != "t_acme_k" {
		t.Errorf("CacheKey = %q", got)
	}
	if v, ok := bootstrapper.Value[string](ctx, "search"); !ok || v != "idx_acme" {
		t.Errorf("Value = %q, %v", v, ok)
	}
	if bootstrapper.Active(ctx, bootstrapper.Redis) {
		t.Error("redis is active without running")
	}
	ended := bootstrapper.Revert(ctx, nil)
	if bootstrapper.Active(ended, bootstrapper.Cache) || bootstrapper.CacheKey(ended, "k") != "k" {
		t.Error("Revert left the cache scope on")
	}
}
