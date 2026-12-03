package pending_test

import (
	"slices"
	"testing"

	laravel "go.laravel.com"

	tenancy "github.com/yousefkadah/laravel-go-multitenancy"
	"github.com/yousefkadah/laravel-go-multitenancy/internal/testapp"
)

func TestPendingTenants(t *testing.T) {
	events := &testapp.Recorder{}
	a := testapp.New(t, testapp.Setup{Options: func(options *laravel.Options) {
		options.Listeners = []laravel.Listener{testapp.Listen[tenancy.PendingTenantCreated](events), testapp.Listen[tenancy.PendingTenantPulled](events)}
	}})

	a.Command("tenants:pending-create --count=2").AssertSuccessful().AssertErrorOutputContains("Created 2 pending tenants")
	a.Command("tenants:pending-create --count=2").AssertSuccessful().AssertErrorOutputContains("already 2")
	if all, _ := a.Tenancy().All(a.Context()); len(all) != 0 {
		t.Fatalf("All lists pending tenants: %v", all)
	}
	a.Command("tenants:list --pending").AssertSuccessful().AssertOutputContains("pending")

	pulled, err := a.Tenancy().PullPending(a.Context(), tenancy.NewTenant{Domains: []string{"acme.test"}, Data: map[string]any{"name": "Acme"}})
	if err != nil {
		t.Fatal(err)
	}
	if pulled.Pending() || pulled.String("name") != "Acme" {
		t.Fatalf("pulled %+v", pulled)
	}
	a.Get("http://acme.test/notes").AssertOK()
	if all, _ := a.Tenancy().All(a.Context()); len(all) != 1 {
		t.Fatalf("after pulling, All lists %d tenants", len(all))
	}

	a.Command("tenants:pending-clear").AssertSuccessful().AssertErrorOutputContains("Deleted 1 pending tenant")
	if pending, _ := a.Tenancy().Pending(a.Context()); len(pending) != 0 {
		t.Fatalf("%d pending tenants are left", len(pending))
	}
	// With no pending tenant left, PullPending creates one.
	if _, err := a.Tenancy().PullPending(a.Context(), tenancy.NewTenant{Domains: []string{"globex.test"}}); err != nil {
		t.Fatal(err)
	}
	a.Get("http://globex.test/").AssertOK()
	if got := events.List(); !slices.Equal(got, []string{"PendingTenantCreated", "PendingTenantCreated", "PendingTenantPulled"}) {
		t.Fatalf("events: %v", got)
	}
}
