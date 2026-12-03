// Package assets serves each tenant's files from its own directory, so a
// template can link to a tenant's uploaded logo.
package assets

import (
	"cmp"
	"context"
	"html/template"
	"io"
	"net/http"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"github.com/yousefkadah/laravel-go-multitenancy/bootstrapper"
	"github.com/yousefkadah/laravel-go-multitenancy/features"
	"github.com/yousefkadah/laravel-go-multitenancy/identification"
)

// DefaultPath is the assets route's default path prefix.
const DefaultPath = "/tenancy/assets"

// TenantAssets serves each tenant's files from its directory of the default
// disk (or Disk), at Path on the tenant's domains, so a template can link to
// an uploaded logo with {{ tenantAsset "logo.png" }}.
type TenantAssets struct {
	// Path is the route's path prefix. Defaults to /tenancy/assets.
	Path string
	// Disk names the disk to serve; empty is the default disk.
	Disk string
}

// Register registers the assets route and the tenantAsset view function.
func (f TenantAssets) Register(app *laravel.Registrar) error {
	f.Path = strings.TrimRight(cmp.Or(f.Path, DefaultPath), "/")
	app.Services(&f)
	app.Web(func(route *routing.Router, _ *config.Config) {
		route.Middleware(identification.Default{}, identification.PreventAccessFromCentralDomains{}).
			Get(f.Path+"/{path...}", f.handle).Name("tenancy.asset")
	})
	app.ViewFuncs(func(ctx context.Context) template.FuncMap {
		return template.FuncMap{"tenantAsset": func(p string) string { return f.Path + "/" + strings.TrimPrefix(p, "/") }}
	})
	return nil
}

func (f *TenantAssets) handle(r *web.Request) *web.Response {
	disk := bootstrapper.Storage(r)
	if f.Disk != "" {
		disk = bootstrapper.Disk(r, f.Disk)
	}
	name := r.PathValue("path")
	file, err := disk.ReadStream(r, name)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	mime, _ := disk.MimeType(r, name)

	return web.Stream(func(w io.Writer) error {
		defer file.Close()
		_, err := io.Copy(w, file)

		return err
	}).WithHeader("Content-Type", cmp.Or(mime, "application/octet-stream"))
}

// Asset returns the URL path of a file in the current tenant's storage, as
// the TenantAssets feature serves it.
func Asset(ctx context.Context, path string) string {
	prefix := DefaultPath
	if f, ok := features.Service[*TenantAssets](ctx); ok {
		prefix = f.Path
	}

	return prefix + "/" + strings.TrimPrefix(path, "/")
}

// GlobalAsset returns the absolute URL of a file in the application's public
// directory, shared by every tenant.
func GlobalAsset(ctx context.Context, path string) string {
	return urls.To(ctx, "/"+strings.TrimPrefix(path, "/"))
}
