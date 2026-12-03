package identification_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.laravel.com/web"

	"github.com/yousefkadah/laravel-go-multitenancy/identification"
	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

func TestStrategiesParse(t *testing.T) {
	if s, err := identification.ParseStrategy("Request_Data"); err != nil || s != identification.RequestData {
		t.Fatalf("ParseStrategy = %q, %v", s, err)
	}
	if _, err := identification.ParseStrategy("cookie"); err == nil {
		t.Fatal("ParseStrategy accepted cookie")
	}
	if identification.Path.HostBased() || !identification.Origin.HostBased() {
		t.Fatal("HostBased is wrong")
	}
}

func TestSubdomainOf(t *testing.T) {
	central := []string{"example.com"}
	if label, ok := identification.SubdomainOf("ACME.example.com", central); !ok || label != "acme" {
		t.Errorf("SubdomainOf = %q, %v", label, ok)
	}
	for _, host := range []string{"example.com", "a.b.example.com", "acme.com"} {
		if _, ok := identification.SubdomainOf(host, central); ok {
			t.Errorf("%s has a subdomain", host)
		}
	}
}

// counting is a resolver that counts its lookups.
type counting struct{ lookups int }

func (*counting) Identifier(r *web.Request) (string, error) { return r.Hostname(), nil }

func (c *counting) Resolve(_ context.Context, host string) (*tenant.Tenant, error) {
	c.lookups++
	if host == "missing.test" {
		return nil, &tenant.NotFoundError{By: "domain", Value: host}
	}

	return &tenant.Tenant{ID: "acme"}, nil
}

func TestCachedResolverCachesHitsOnly(t *testing.T) {
	inner := &counting{}
	resolver := identification.Cached(inner, time.Minute)
	ctx := context.Background()
	for range 3 {
		_, _ = resolver.Resolve(ctx, "acme.test")
		_, _ = resolver.Resolve(ctx, "missing.test")
	}
	if inner.lookups != 4 {
		t.Fatalf("%d lookups reached the resolver, want 1 hit and 3 misses", inner.lookups)
	}
	resolver.Forget("acme")
	_, _ = resolver.Resolve(ctx, "acme.test")
	if inner.lookups != 5 {
		t.Fatal("Forget didn't forget acme")
	}
}

func TestErrorWrapsTheResolversError(t *testing.T) {
	var err error = &identification.Error{Strategy: identification.Domain, Identifier: "x.test", Err: &tenant.NotFoundError{By: "domain", Value: "x.test"}}
	if !errors.Is(err, identification.ErrCouldNotIdentify) || !errors.Is(err, tenant.ErrNotFound) {
		t.Fatal("the error doesn't match its sentinels")
	}
	if status := web.StatusOf(err); status != 404 {
		t.Fatalf("the error renders as %d", status)
	}
}
