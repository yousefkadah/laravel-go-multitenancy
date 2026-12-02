package main

import (
	"context"
	"fmt"
	"html"
	"log/slog"
	"net/http"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/queue"
	"go.laravel.com/routing"
	"go.laravel.com/schema"
	"go.laravel.com/web"

	tenancy "github.com/yousefkadah/laravel-go-multitenancy"
)

// Options is the application: Laravel's options wrapped by tenancy.Install.
func Options() laravel.Options {
	return tenancy.Install(laravel.Options{
		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: []db.Migration{{Name: "0001_01_01_000002_create_jobs_table", Run: queue.CreateTables}},
		Jobs:       []any{CountNote{}},
	}, func(cfg *tenancy.Config) {
		cfg.CentralRoutes = central
		cfg.TenantRoutes = tenant
		cfg.TenantMigrations = []db.Migration{
			{Name: "2026_12_03_000001_create_notes_table", Run: createNotesTable},
		}
	})
}

// central are the routes of the central site, on the first central domain.
func central(route *routing.Router, _ *config.Config) {
	route.Get("/", func(r *web.Request) *web.Response {
		return web.HTML(`<h1>Notes for teams</h1>
<form method="post" action="/signup">
  <input name="company" placeholder="acme" pattern="[a-z0-9-]+" required>
  <button>Create my workspace</button>
</form>`)
	})
	route.Post("/signup", func(r *web.Request) *web.Response {
		company := strings.ToLower(r.FormValue("company"))
		t := tenancy.From(r)
		// Creating the tenant creates and migrates its database.
		created, err := t.Create(r, tenancy.NewTenant{ID: company, Domains: []string{company}})
		if err != nil {
			return web.Fail(err)
		}
		return tenancy.RedirectToTenant(r, created, "/")
	})
}

// tenant are the routes each company reaches on its subdomain. Nothing here
// mentions the tenant: the queries run on the company's own database.
func tenant(route *routing.Router, _ *config.Config) {
	route.Get("/", func(r *web.Request) *web.Response {
		notes, err := db.Table("notes").OrderBy("id").Pluck[string](r, "body")
		if err != nil {
			return web.Fail(err)
		}
		var list strings.Builder
		for _, note := range notes {
			fmt.Fprintf(&list, "<li>%s</li>", html.EscapeString(note))
		}
		return web.HTML(fmt.Sprintf(`<h1>%s's notes</h1><ul>%s</ul>
<form method="post" action="/notes"><input name="body" required><button>Add</button></form>`,
			html.EscapeString(tenancy.ID(r)), list.String()))
	})
	route.Post("/notes", func(r *web.Request) *web.Response {
		if err := db.Table("notes").Insert(r, db.Values{"body": r.FormValue("body")}); err != nil {
			return web.Fail(err)
		}
		// The job runs in this company's database too.
		if _, err := queue.Dispatch(r, CountNote{}); err != nil {
			return web.Fail(err)
		}
		return web.Redirect("/").WithStatus(http.StatusSeeOther)
	})
}

func createNotesTable(ctx context.Context) error {
	return schema.Create(ctx, "notes", func(table *schema.Blueprint) {
		table.ID()
		table.Text("body")
		table.Timestamps()
	})
}

// CountNote is a queued job that knows nothing about tenants.
type CountNote struct{}

func (CountNote) Handle(ctx context.Context) error {
	count, err := db.Table("notes").Count(ctx)
	if err != nil {
		return err
	}
	// The log line carries tenant=<id> without being told.
	slog.InfoContext(ctx, "notes counted", "count", count)

	return nil
}
