// Package tenancytest helps test applications that use
// github.com/yousefkadah/laravel-go-multitenancy with go.laravel.com/laraveltest:
//
//	func TestDashboard(t *testing.T) {
//		client := tests.New(t)
//		acme := tenancytest.Tenant(t, client, "acme", "acme.test")
//
//		client.Get(tenancytest.URL(t, client, acme, "/dashboard")).AssertOK()
//
//		ctx := tenancytest.Context(t, client, acme)
//		count, _ := db.Table("projects").Count(ctx) // acme's database
//	}
package tenancytest

import (
	"context"
	"testing"

	"go.laravel.com/laraveltest"

	tenancy "github.com/yousefkadah/laravel-go-multitenancy"
)

// Tenant creates a tenant with id and domains, running the lifecycle
// (database, migrations, seeders) as the application's config says, and
// deletes it with its database when the test ends.
func Tenant(t testing.TB, client *laraveltest.Client, id string, domains ...string) *tenancy.Tenant {
	t.Helper()

	return Create(t, client, tenancy.NewTenant{ID: id, Domains: domains})
}

// Create is Tenant with data and a generated ID.
func Create(t testing.TB, client *laraveltest.Client, nt tenancy.NewTenant) *tenancy.Tenant {
	t.Helper()
	ctx := client.Context()
	tenant, err := tenancy.From(ctx).Create(ctx, nt)
	if err != nil {
		t.Fatalf("tenancytest: couldn't create tenant %s: %v", nt.ID, err)
	}
	t.Cleanup(func() {
		ctx := client.Context()
		if err := tenancy.From(ctx).Delete(context.WithoutCancel(ctx), tenant.ID); err != nil {
			t.Errorf("tenancytest: couldn't delete tenant %s: %v", tenant.ID, err)
		}
	})

	return tenant
}

// Context returns the client's context running in tenant: its database,
// cache prefix, disks, and queued jobs are the tenant's.
func Context(t testing.TB, client *laraveltest.Client, tenant *tenancy.Tenant) context.Context {
	t.Helper()
	ctx, err := tenancy.Initialize(client.Context(), tenant)
	if err != nil {
		t.Fatalf("tenancytest: couldn't initialize tenant %s: %v", tenant.ID, err)
	}

	return ctx
}

// URL returns the absolute URL of path on the tenant's primary domain, for
// requests to the tenant's routes:
//
//	client.Get(tenancytest.URL(t, client, acme, "/dashboard"))
func URL(t testing.TB, client *laraveltest.Client, tenant *tenancy.Tenant, path string) string {
	t.Helper()
	ctx := client.Context()
	url, err := tenancy.From(ctx).URL(ctx, tenant, path)
	if err != nil {
		t.Fatalf("tenancytest: %v", err)
	}

	return url
}
