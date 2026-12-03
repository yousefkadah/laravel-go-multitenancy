package tenancy

import (
	"context"
	"html/template"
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
