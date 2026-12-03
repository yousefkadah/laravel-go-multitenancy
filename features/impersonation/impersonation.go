// Package impersonation lets someone in the central application sign in
// to a tenant as one of the tenant's users, such as for support.
package impersonation

import (
	"cmp"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/yousefkadah/laravel-go-multitenancy/features"
	"github.com/yousefkadah/laravel-go-multitenancy/identification"
	"github.com/yousefkadah/laravel-go-multitenancy/migrations"
	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// Impersonation lets someone in the central application sign in to a
// tenant as one of the tenant's users, such as for support. The central
// application calls [URL] (tenancy.Tenancy.ImpersonationURL) and redirects to the URL it
// returns; the tenant route it points to checks the one-time token, signs
// the user in with Login, and redirects.
//
//	tenancy.Install(options, func(cfg *tenancy.Config) {
//		cfg.Features = append(cfg.Features, impersonation.Impersonation{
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

// Register registers the feature's migration and route.
func (f Impersonation) Register(app *laravel.Registrar) error {
	if f.Login == nil {
		return errors.New("Impersonation needs a Login function")
	}
	if f.TTL <= 0 {
		f.TTL = time.Minute
	}
	f.Path = strings.TrimRight(cmp.Or(f.Path, "/tenancy/impersonate"), "/")
	app.Migrations(migrations.ImpersonationTokens)
	app.Services(&f)
	app.Web(func(route *routing.Router, _ *config.Config) {
		route.Middleware(identification.Default{}, identification.PreventAccessFromCentralDomains{}).
			Get(f.Path+"/{token}", f.handle).Name("tenancy.impersonate")
	})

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

func (f *Impersonation) handle(r *web.Request) *web.Response {
	tn, ok := tenant.Current(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	ctx := tenant.Central(r)
	tokens, err := db.Table(migrations.ImpersonationTokensTable).WhereEq("token", r.PathValue("token")).Get[impersonationToken](ctx)
	if err != nil {
		return web.Fail(err)
	}
	if len(tokens) == 0 || tokens[0].TenantID != tn.ID {
		return web.Abort(http.StatusForbidden)
	}
	token := tokens[0]
	// Claim the token by deleting it: only the request whose delete removed
	// the row may sign in, so two requests racing with one token can't both.
	claimed, err := db.Table(migrations.ImpersonationTokensTable).WhereEq("token", token.Token).Delete(ctx)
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

	return web.Redirect(cmp.Or(token.RedirectURL, "/"))
}

// URL creates a one-time token that signs userID in to the
// tenant with tenantID, and returns the URL on the tenant's domain that uses
// it. After signing in, the user lands on redirect (/ when empty). It needs
// the Impersonation feature.
func URL(ctx context.Context, t features.Tenancy, tenantID, userID, redirect string) (string, error) {
	f, ok := features.Service[*Impersonation](ctx)
	if !ok {
		return "", errors.New("tenancy: ImpersonationURL needs the Impersonation feature in Config.Features")
	}
	tn, err := t.Find(ctx, tenantID)
	if err != nil {
		return "", err
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	token := hex.EncodeToString(raw)
	err = db.Table(migrations.ImpersonationTokensTable).Insert(tenant.Central(ctx), db.Values{
		"token":        token,
		"tenant_id":    tn.ID,
		"user_id":      userID,
		"redirect_url": cmp.Or(redirect, "/"),
		"created_at":   time.Now().UTC(),
	})
	if err != nil {
		return "", err
	}

	return t.URL(ctx, tn, f.Path+"/"+token)
}
