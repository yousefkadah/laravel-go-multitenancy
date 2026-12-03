package tenancy

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/routing"
	"go.laravel.com/urls"
	"go.laravel.com/web"
)

// Impersonation lets someone in the central application sign in to a
// tenant as one of the tenant's users, such as for support. The central
// application calls [Tenancy.ImpersonationURL] and redirects to the URL it
// returns; the tenant route it points to checks the one-time token, signs
// the user in with Login, and redirects.
//
//	tenancy.Install(options, func(cfg *tenancy.Config) {
//		cfg.Features = append(cfg.Features, tenancy.Impersonation{
//			Login: func(r *web.Request, userID string) error {
//				user, err := model.Find[models.User](r, userID)
//				if err != nil {
//					return err
//				}
//				return auth.Login(r, &user, false)
//			},
//		})
//	})
//
// The feature registers the tenant_user_impersonation_tokens migration and
// the GET /tenancy/impersonate/{token} tenant route.
type Impersonation struct {
	// Login signs the user with userID in, in the tenant. Required.
	Login func(r *web.Request, userID string) error
	// TTL is how long a token is valid. Defaults to 60 seconds.
	TTL time.Duration
	// Path is the tenant route's path prefix. Defaults to
	// /tenancy/impersonate.
	Path string
}

const impersonationTable = "tenant_user_impersonation_tokens"

// Register registers the feature's migration and route.
func (f Impersonation) Register(t *Tenancy, app *laravel.Registrar) error {
	if f.Login == nil {
		return errors.New("Impersonation needs a Login function")
	}
	if f.TTL <= 0 {
		f.TTL = time.Minute
	}
	f.Path = strings.TrimRight(cmpOr(f.Path, "/tenancy/impersonate"), "/")
	app.Migrations(ImpersonationMigration)
	identification := t.Config().Identification
	app.Web(func(route *routing.Router, _ *config.Config) {
		route.Middleware(identification, PreventAccessFromCentralDomains{}).
			Get(f.Path+"/{token}", f.handle).Name("tenancy.impersonate")
	})
	t.mu.Lock()
	t.impersonationPath = f.Path
	t.mu.Unlock()

	return nil
}

type impersonationToken struct {
	Token       string
	TenantID    string
	UserID      string
	AuthGuard   *string
	RedirectURL string
	CreatedAt   time.Time
}

func (f Impersonation) handle(r *web.Request) *web.Response {
	tenant, ok := Current(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	ctx := centralCtx(r)
	tokens, err := db.Table(impersonationTable).WhereEq("token", r.PathValue("token")).Get[impersonationToken](ctx)
	if err != nil {
		return web.Fail(err)
	}
	if len(tokens) == 0 || tokens[0].TenantID != tenant.ID {
		return web.Abort(http.StatusForbidden)
	}
	token := tokens[0]
	// Claim the token by deleting it: only the request whose delete removed
	// the row may sign in, so two requests racing with one token can't both.
	claimed, err := db.Table(impersonationTable).WhereEq("token", token.Token).Delete(ctx)
	if err != nil {
		return web.Fail(err)
	}
	if claimed == 0 {
		return web.Abort(http.StatusForbidden)
	}
	if time.Since(token.CreatedAt) > f.TTL {
		return web.Abort(http.StatusForbidden)
	}
	if err := f.Login(r, token.UserID); err != nil {
		return web.Fail(err)
	}

	return web.Redirect(cmpOr(token.RedirectURL, "/"))
}

// ImpersonationURL creates a one-time token that signs userID in to the
// tenant with tenantID, and returns the URL on the tenant's domain that uses
// it. After signing in, the user lands on redirect (/ when empty). It needs
// the Impersonation feature.
func (t *Tenancy) ImpersonationURL(ctx context.Context, tenantID, userID, redirect string) (string, error) {
	t.mu.RLock()
	path := t.impersonationPath
	t.mu.RUnlock()
	if path == "" {
		return "", errors.New("tenancy: ImpersonationURL needs the Impersonation feature in Config.Features")
	}
	tenant, err := t.Find(ctx, tenantID)
	if err != nil {
		return "", err
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	token := hex.EncodeToString(raw)
	err = db.Table(impersonationTable).Insert(centralCtx(ctx), db.Values{
		"token":        token,
		"tenant_id":    tenant.ID,
		"user_id":      userID,
		"redirect_url": cmpOr(redirect, "/"),
		"created_at":   time.Now().UTC(),
	})
	if err != nil {
		return "", err
	}

	return t.URL(ctx, tenant, path+"/"+token)
}

// URL returns the absolute URL of path on the tenant's primary domain: its
// first domain, or its subdomain of the first central domain when that
// domain has no dot. Use it to link to a tenant from the central
// application, a queued job, or a command. Inside a tenant's request,
// Laravel's own urls.To and urls.Route already use the tenant's host.
func (t *Tenancy) URL(ctx context.Context, tenant *Tenant, path string) (string, error) {
	host, err := t.PrimaryHost(ctx, tenant)
	if err != nil {
		return "", err
	}
	scheme := "https"
	if t.appCfg != nil {
		if app, err := url.Parse(t.appCfg.App.URL); err == nil && app.Scheme != "" {
			scheme = app.Scheme
			if port := app.Port(); port != "" {
				host += ":" + port
			}
		}
	}

	return scheme + "://" + host + "/" + strings.TrimPrefix(path, "/"), nil
}

// PrimaryHost returns the host of the tenant's primary domain, as [URL]
// uses it.
func (t *Tenancy) PrimaryHost(ctx context.Context, tenant *Tenant) (string, error) {
	domains := tenant.Domains
	if len(domains) == 0 {
		var err error
		if domains, err = t.Domains(ctx, tenant.ID); err != nil {
			return "", err
		}
	}
	if len(domains) == 0 {
		return "", fmt.Errorf("tenancy: tenant %s has no domain", tenant.ID)
	}
	host := domains[0].Domain
	if !strings.Contains(host, ".") {
		if central := t.Config().CentralDomains; len(central) > 0 {
			host += "." + central[0]
		}
	}

	return host, nil
}

// RedirectToTenant returns a redirect to path on the tenant's primary domain,
// such as after sign-up in the central application. It's the
// CrossDomainRedirect feature of other tenancy packages.
func RedirectToTenant(ctx context.Context, tenant *Tenant, path string) *web.Response {
	location, err := From(ctx).URL(ctx, tenant, path)
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(location)
}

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
func (f TenantAssets) Register(t *Tenancy, app *laravel.Registrar) error {
	f.Path = strings.TrimRight(cmpOr(f.Path, "/tenancy/assets"), "/")
	identification := t.Config().Identification
	app.Web(func(route *routing.Router, _ *config.Config) {
		route.Middleware(identification, PreventAccessFromCentralDomains{}).
			Get(f.Path+"/{path...}", f.handle).Name("tenancy.asset")
	})
	app.ViewFuncs(func(ctx context.Context) template.FuncMap {
		return template.FuncMap{"tenantAsset": func(p string) string { return f.Path + "/" + strings.TrimPrefix(p, "/") }}
	})
	t.mu.Lock()
	t.assetPath = f.Path
	t.mu.Unlock()

	return nil
}

func (f TenantAssets) handle(r *web.Request) *web.Response {
	disk := Storage(r)
	if f.Disk != "" {
		disk = Disk(r, f.Disk)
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
	}).WithHeader("Content-Type", cmpOr(mime, "application/octet-stream"))
}

// Asset returns the URL path of a file in the current tenant's storage, as
// the TenantAssets feature serves it.
func Asset(ctx context.Context, path string) string {
	t := From(ctx)
	t.mu.RLock()
	prefix := t.assetPath
	t.mu.RUnlock()

	return cmpOr(prefix, "/tenancy/assets") + "/" + strings.TrimPrefix(path, "/")
}

// GlobalAsset returns the absolute URL of a file in the application's public
// directory, shared by every tenant.
func GlobalAsset(ctx context.Context, path string) string {
	return urls.To(ctx, "/"+strings.TrimPrefix(path, "/"))
}

// Setting returns the value of key in the current tenant's data, or fallback
// outside a tenant or when the tenant hasn't set it. Laravel Go's config
// isn't per request, so code that should follow a tenant setting, such as a
// mail from-address, reads it here:
//
//	from := tenancy.Setting(r, "mail_from_address", cfg.Mail.From.Address)
func Setting[T any](ctx context.Context, key string, fallback T) T {
	tenant, ok := Current(ctx)
	if !ok {
		return fallback
	}
	raw, ok := tenant.Get(key)
	if !ok || raw == nil {
		return fallback
	}
	if value, ok := raw.(T); ok {
		return value
	}
	// JSON numbers decode as float64: convert through JSON for other types.
	encoded, err := json.Marshal(raw)
	if err != nil {
		return fallback
	}
	var value T
	if err := json.Unmarshal(encoded, &value); err != nil {
		return fallback
	}

	return value
}

// CreatePending creates count pending tenants: tenants whose database is
// created, migrated, and seeded ahead of time, so sign-up can claim one with
// [Tenancy.PullPending] instantly. All and Select leave them out.
func (t *Tenancy) CreatePending(ctx context.Context, count int) ([]*Tenant, error) {
	created := make([]*Tenant, 0, count)
	for range count {
		tenant, err := t.Create(ctx, NewTenant{Data: map[string]any{DataPending: time.Now().UTC().Format(time.RFC3339)}})
		if err != nil {
			return created, err
		}
		created = append(created, tenant)
		if err := event.Dispatch(centralCtx(ctx), PendingTenantCreated{Tenant: tenant}); err != nil {
			return created, err
		}
	}

	return created, nil
}

// Pending returns the pending tenants, oldest first.
func (t *Tenancy) Pending(ctx context.Context) ([]Tenant, error) {
	return tenants().WhereJSONContainsKey("data->" + DataPending).OrderBy("created_at").OrderBy("id").Get[Tenant](centralCtx(ctx))
}

// PullPending claims the oldest pending tenant, gives it nt's data and
// domains, and returns it. With no pending tenant, it creates the tenant
// as Create does. A pulled tenant keeps the ID it was created with, so
// nt.ID must be empty.
func (t *Tenancy) PullPending(ctx context.Context, nt NewTenant) (*Tenant, error) {
	if nt.ID != "" {
		return nil, errors.New("tenancy: PullPending keeps the pending tenant's ID: leave NewTenant.ID empty")
	}
	names := make([]string, 0, len(nt.Domains))
	for _, domain := range nt.Domains {
		name, err := normalizeDomain(domain)
		if err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	cctx := centralCtx(End(ctx))
	var pulled *Tenant
	err := db.Transaction(cctx, func(ctx context.Context) error {
		candidates, err := tenants().WhereJSONContainsKey("data->" + DataPending).OrderBy("created_at").OrderBy("id").Limit(1).LockForUpdate().Get[Tenant](ctx)
		if err != nil || len(candidates) == 0 {
			return err
		}
		tenant := candidates[0]
		if tenant.Data.V == nil {
			tenant.Data.V = map[string]any{}
		}
		delete(tenant.Data.V, DataPending)
		for key, value := range nt.Data {
			tenant.Data.V[key] = value
		}
		now := time.Now().UTC()
		tenant.UpdatedAt = now
		updated, err := tenants().WhereEq("id", tenant.ID).WhereJSONContainsKey("data->"+DataPending).Update(ctx, db.Values{"data": tenant.Data, "updated_at": now})
		if err != nil || updated == 0 {
			return err
		}
		for _, name := range names {
			domain, err := insertDomain(ctx, tenant.ID, name, now)
			if err != nil {
				return err
			}
			tenant.Domains = append(tenant.Domains, domain)
		}
		pulled = &tenant

		return nil
	})
	if err != nil {
		return nil, err
	}
	if pulled == nil {
		return t.Create(ctx, nt)
	}
	t.resolved.forgetTenant(pulled.ID)
	if err := event.Dispatch(cctx, PendingTenantPulled{Tenant: pulled}); err != nil {
		return pulled, err
	}
	if err := event.Dispatch(cctx, TenantUpdated{Tenant: pulled}); err != nil {
		return pulled, err
	}
	for _, domain := range pulled.Domains {
		if err := event.Dispatch(cctx, DomainCreated{Tenant: pulled, Domain: domain}); err != nil {
			return pulled, err
		}
	}

	return pulled, nil
}

// ClearPending deletes the pending tenants created before olderThan ago
// (every pending tenant when olderThan is zero), with their databases, and
// returns how many it deleted.
func (t *Tenancy) ClearPending(ctx context.Context, olderThan time.Duration) (int, error) {
	pending, err := t.Pending(ctx)
	if err != nil {
		return 0, err
	}
	cutoff := time.Now().Add(-olderThan)
	deleted := 0
	for _, tenant := range pending {
		if olderThan > 0 && tenant.CreatedAt.After(cutoff) {
			continue
		}
		if err := t.Delete(ctx, tenant.ID); err != nil {
			return deleted, err
		}
		deleted++
	}

	return deleted, nil
}

// cmpOr returns the first of values that isn't empty.
func cmpOr(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}

	return ""
}
