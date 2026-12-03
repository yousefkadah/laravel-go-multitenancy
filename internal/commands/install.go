package commands

import (
	"bufio"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"go.laravel.com/console"
)

// installCommand is tenancy:install.
type installCommand struct{}

func (*installCommand) Name() string { return "tenancy:install" }
func (*installCommand) Description() string {
	return "Create the tenant routes and tenant migrations files, and show how to finish installing"
}

func (cmd *installCommand) Run(ctx context.Context, c *console.Console) error {
	module := modulePath()
	files := []struct{ path, body string }{
		{"routes/tenant.go", tenantRoutesFile(module)},
		{"database/migrations/tenant/migrations.go", tenantMigrationsFile},
	}
	for _, file := range files {
		created, err := writeIfMissing(file.path, file.body)
		switch {
		case err != nil:
			return err
		case created:
			c.Successf("Created %s.", file.path)
		default:
			c.Infof("%s already exists.", file.path)
		}
	}
	added, err := appendEnv(".env.example")
	if err != nil {
		return err
	}
	if added {
		c.Success("Added the TENANCY_* settings to .env.example.")
	}
	c.NewLine()
	c.Note("Finish installing in bootstrap/app.go", installInstructions(module))

	return nil
}

// modulePath returns the module path in ./go.mod, or "app".
func modulePath() string {
	file, err := os.Open("go.mod")
	if err != nil {
		return "app"
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		if module, ok := strings.CutPrefix(strings.TrimSpace(scanner.Text()), "module "); ok {
			return strings.Trim(strings.TrimSpace(module), `"`)
		}
	}

	return "app"
}

// writeIfMissing writes body to path unless path exists, and reports
// whether it wrote it.
func writeIfMissing(path, body string) (bool, error) {
	if _, err := os.Stat(path); err == nil {
		return false, nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return false, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false, err
	}

	return true, os.WriteFile(path, []byte(body), 0o644)
}

const envBlock = `
# Multi-tenancy (github.com/yousefkadah/laravel-go-multitenancy)
TENANCY_CENTRAL_DOMAINS=localhost,127.0.0.1
TENANCY_BOOTSTRAPPERS=database,cache,filesystem,queue
TENANCY_DB_PREFIX=tenant
TENANCY_DB_SUFFIX=
TENANCY_DB_TEMPLATE_CONNECTION=
TENANCY_POSTGRES_MODE=database
TENANCY_CACHE_PREFIX=tenant_%tenant%_
TENANCY_FILESYSTEM_SUFFIX=tenant%tenant%
TENANCY_HEADER=X-Tenant
TENANCY_QUERY_PARAMETER=tenant
TENANCY_PATH_PARAMETER=tenant
TENANCY_RESOLVER_CACHE_TTL=0
TENANCY_CREATE_DATABASE=true
TENANCY_MIGRATE_DATABASE=true
TENANCY_SEED_DATABASE=false
TENANCY_DELETE_DATABASE=true
TENANCY_QUEUE_LIFECYCLE=false
`

// appendEnv appends the TENANCY_* settings to path when it exists and
// doesn't have them, and reports whether it did.
func appendEnv(path string) (bool, error) {
	current, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil || strings.Contains(string(current), "TENANCY_CENTRAL_DOMAINS") {
		return false, err
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		return false, err
	}
	if _, err := file.WriteString(envBlock); err != nil {
		file.Close()
		return false, err
	}

	return true, file.Close()
}

func tenantRoutesFile(module string) string {
	return `package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/yousefkadah/laravel-go-multitenancy"
)

// Tenant registers the tenant routes. The package identifies the tenant
// before they run, so every query, cache call, and queued job inside them
// is the tenant's.
func Tenant(route *routing.Router, cfg *config.Config) {
	route.Get("/", func(r *web.Request) *web.Response {
		return web.Text("This is tenant " + tenancy.ID(r))
	})
}
`
}

const tenantMigrationsFile = `package tenant

import "go.laravel.com/db"

// All are the migrations of each tenant's database. tenants:migrate runs
// them; the central migrate command never does.
var All = []db.Migration{}
`

func installInstructions(module string) string {
	return `Wrap your options with tenancy.Install and hand it the tenant routes and migrations:

    import (
        "github.com/yousefkadah/laravel-go-multitenancy"
        "` + module + `/database/migrations/tenant"
    )

    func Options() laravel.Options {
        return tenancy.Install(laravel.Options{ /* ... */ }, func(cfg *tenancy.Config) {
            cfg.TenantRoutes = routes.Tenant
            cfg.TenantMigrations = tenant.All
        })
    }

Then run migrate to create the tenants and domains tables, and
tenants:create acme --domain=acme.localhost to create your first tenant.
Run workers with tenants:queue-work instead of queue:work.`
}
