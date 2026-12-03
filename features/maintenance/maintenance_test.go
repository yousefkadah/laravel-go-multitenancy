package maintenance_test

import (
	"testing"

	"github.com/yousefkadah/laravel-go-multitenancy/internal/testapp"
)

func TestMaintenanceModeAnswers503(t *testing.T) {
	a := testapp.New(t, testapp.Setup{})
	a.Create("acme", "acme.test")
	a.Create("globex", "globex.test")

	a.Command(`tenants:down --tenants=acme --message="Back soon" --retry=60 --secret=letmein`).AssertSuccessful()
	a.Get("http://acme.test/").AssertServiceUnavailable().AssertSee("Back soon").AssertHeader("Retry-After", "60")
	a.WithHeader("X-Tenancy-Bypass", "letmein").Get("http://acme.test/").AssertOK()
	a.Get("http://globex.test/").AssertOK()
	a.Command("tenants:list").AssertSuccessful().AssertOutputContains("maintenance")

	a.Command("tenants:up --tenants=acme").AssertSuccessful()
	a.Get("http://acme.test/").AssertOK()
}
