package tenancytest_test

import (
	"context"
	"path/filepath"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/schema"
	"go.laravel.com/web"

	tenancy "github.com/yousefkadah/laravel-go-multitenancy"
	"github.com/yousefkadah/laravel-go-multitenancy/tenancytest"
)

func TestHelpersCreateUseAndCleanUpATenant(t *testing.T) {
	dir := t.TempDir()
	options := tenancy.Install(laravel.Options{Drivers: []db.Driver{sqlite.Driver}}, func(cfg *tenancy.Config) {
		cfg.TenantMigrations = []db.Migration{{Name: "0001_create_items", Run: func(ctx context.Context) error {
			return schema.Create(ctx, "items", func(table *schema.Blueprint) { table.ID() })
		}}}
		cfg.TenantRoutes = func(route *routing.Router, _ *config.Config) {
			route.Get("/", func(r *web.Request) *web.Response { return web.Text("hello " + tenancy.ID(r)) })
		}
	})
	client := laraveltest.New(t, options, laraveltest.Env(map[string]string{
		"DATABASE_URL":            "sqlite:" + filepath.Join(dir, "central.sqlite"),
		"TENANCY_CENTRAL_DOMAINS": "central.test",
		"APP_URL":                 "http://central.test",
	}))
	client.Command("migrate --force").AssertSuccessful()

	t.Run("in a subtest", func(t *testing.T) {
		acme := tenancytest.Tenant(t, client, "acme", "acme")
		client.Get(tenancytest.URL(t, client, acme, "/")).AssertOK().AssertSee("hello acme")
		if exists, err := schema.HasTable(tenancytest.Context(t, client, acme), "items"); err != nil || !exists {
			t.Fatalf("the tenant's database has no items table: %v", err)
		}
	})
	if _, err := tenancy.From(client.Context()).Find(client.Context(), "acme"); err == nil {
		t.Fatal("the tenant outlived its test")
	}
}
