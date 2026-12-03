package tenancy

import (
	"slices"
	"strings"
	"testing"
	"time"

	"go.laravel.com/config"

	"github.com/yousefkadah/laravel-go-multitenancy/bootstrapper"
	"github.com/yousefkadah/laravel-go-multitenancy/database"
	"github.com/yousefkadah/laravel-go-multitenancy/lifecycle"
)

func TestReadConfigHasTheSharedDefaults(t *testing.T) {
	cfg, err := readConfig(config.NewEnv(nil))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(cfg.Bootstrappers, bootstrapper.Defaults) {
		t.Errorf("Bootstrappers = %v", cfg.Bootstrappers)
	}
	if cfg.Database.PostgresMode != database.PostgresDatabase || cfg.LifecycleMode != lifecycle.Sync {
		t.Errorf("modes = %s, %s", cfg.Database.PostgresMode, cfg.LifecycleMode)
	}
	if cfg.CachePrefix != "tenant_%tenant%_" || cfg.Database.Prefix != "tenant" || !slices.Equal(cfg.CentralDomains, []string{"localhost", "127.0.0.1"}) {
		t.Errorf("cfg = %+v", cfg)
	}
}

func TestReadConfigParsesEnumsAndRefusesTypos(t *testing.T) {
	cfg, err := readConfig(config.NewEnv(map[string]string{
		"TENANCY_BOOTSTRAPPERS":      "database,redis",
		"TENANCY_POSTGRES_MODE":      "SCHEMA",
		"TENANCY_QUEUE_LIFECYCLE":    "true",
		"TENANCY_RESOLVER_CACHE_TTL": "60",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(cfg.Bootstrappers, []bootstrapper.Kind{bootstrapper.Database, bootstrapper.Redis}) || cfg.Database.PostgresMode != database.PostgresSchema || cfg.LifecycleMode != lifecycle.Queued || cfg.ResolverCacheTTL != time.Minute {
		t.Fatalf("cfg = %+v", cfg)
	}

	_, err = readConfig(config.NewEnv(map[string]string{"TENANCY_BOOTSTRAPPERS": "database,mailer", "TENANCY_POSTGRES_MODE": "cluster"}))
	if err == nil || !strings.Contains(err.Error(), `"mailer"`) || !strings.Contains(err.Error(), `"cluster"`) {
		t.Fatalf("typos gave %v", err)
	}
}
