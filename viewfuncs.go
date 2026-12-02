package tenancy

import (
	"context"
	"html/template"

	laravel "go.laravel.com"
)

func viewFuncs(ctx context.Context) template.FuncMap {
	return template.FuncMap{
		"tenant": func() *Tenant {
			tenant, _ := Current(ctx)
			return tenant
		},
		"tenantID": func() string { return ID(ctx) },
	}
}

// Feature is an optional feature of the package, listed in Config.Features.
type Feature interface {
	Register(t *Tenancy, app *laravel.Registrar) error
}
