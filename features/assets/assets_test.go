package assets_test

import (
	"testing"

	tenancy "github.com/yousefkadah/laravel-go-multitenancy"
	"github.com/yousefkadah/laravel-go-multitenancy/internal/testapp"
)

func TestTenantAssetsServeEachTenantsOwnFiles(t *testing.T) {
	a := testapp.New(t, testapp.Setup{Configure: func(cfg *tenancy.Config) {
		cfg.Features = append(cfg.Features, tenancy.TenantAssets{})
	}})
	acme := a.In(a.Create("acme", "acme.test"))
	a.Create("globex", "globex.test")
	if err := tenancy.Storage(acme).Put(acme, "logo.txt", []byte("acme logo")); err != nil {
		t.Fatal(err)
	}

	a.Get("http://acme.test/tenancy/assets/logo.txt").AssertOK().AssertSee("acme logo")
	a.Get("http://globex.test/tenancy/assets/logo.txt").AssertNotFound()
	a.Get("http://acme.test/tenancy/assets/../../central.sqlite").AssertNotFound()
	if got := tenancy.Asset(acme, "logo.txt"); got != "/tenancy/assets/logo.txt" {
		t.Fatalf("Asset = %s", got)
	}
}
