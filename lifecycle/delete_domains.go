package lifecycle

import (
	"context"

	"go.laravel.com/event"

	"github.com/yousefkadah/laravel-go-multitenancy/events"
	"github.com/yousefkadah/laravel-go-multitenancy/tenant"
)

// DeleteDomains removes each of t's domains and dispatches DomainDeleted
// for it.
func (r *Runner) DeleteDomains(ctx context.Context, t *tenant.Tenant) error {
	cctx := tenant.Central(ctx)
	domains := t.Domains
	if len(domains) == 0 {
		var err error
		if domains, err = r.Tenants.Domains(cctx, t.ID); err != nil {
			return err
		}
	}
	for _, domain := range domains {
		if err := r.Tenants.RemoveDomain(cctx, domain.Domain); err != nil {
			return err
		}
		if err := event.Dispatch(cctx, events.DomainDeleted{Tenant: t, Domain: domain}); err != nil {
			return err
		}
	}

	return nil
}

// DeleteDomainsJob is the job of the [DeleteDomains] step.
type DeleteDomainsJob struct{ Runner *Runner }

// Step is delete_domains.
func (DeleteDomainsJob) Step() Step { return DeleteDomains }

// Run removes the tenant's domains.
func (j DeleteDomainsJob) Run(ctx context.Context, t *tenant.Tenant) error {
	return j.Runner.DeleteDomains(ctx, t)
}
