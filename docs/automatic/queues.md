# Queues & jobs

A job dispatched inside a tenant runs in that tenant. How that happens
depends on the queue.

## The sync queue

Jobs on the `sync` connection run immediately, with the dispatching context,
so they're already in the tenant. Nothing to do.

## Workers: `tenants:queue-work`

Run your workers with `tenants:queue-work` instead of `queue:work`. It takes
the same arguments and flags (`CONNECTION`, `--queue`, `--concurrency`,
`--sleep`, `--max-jobs`, `--max-time`, `--stop-when-empty`) and honors
`queue:restart`.

```sh
go run . tenants:queue-work redis --queue=high,default
```

Before each job, it reads the tenant ID that the job's payload carries,
initializes that tenant, and only then lets Laravel Go decode and run the job.
So everything about the job runs in the tenant: the models it holds, its
queries, its cache calls, Laravel's own queued mail, notifications, and
listeners, and the steps of workflows started in the tenant. Jobs dispatched outside tenants run centrally. A job whose tenant
was deleted is deleted.

The queue's own bookkeeping (the `jobs` and `failed_jobs` tables, batches)
stays on its configured connection, in the central database.

## Laravel's `queue:work`: `TenantAware`

If you keep `queue:work`, embed `tenancy.TenantAware` in each tenant job:

```go
type SendInvoice struct {
	tenancy.TenantAware
	InvoiceID int64
}
```

`TenantAware` adds job middleware that restores the tenant before `Handle`
runs. A job that defines its own `Middleware` method lists
`tenancy.JobMiddleware` in it instead.

`queue:work` decodes a job's arguments before middleware runs, so a model
argument would be loaded from the central database: pass IDs, not models, to
`TenantAware` jobs, or use `tenants:queue-work`.

## Anywhere else

`tenancy.Restore(ctx)` returns the context in the tenant the queued context
carries, for code that runs from the queue some other way:

```go
func SyncInvoice(ctx context.Context, e events.InvoicePaid) error {
	ctx, err := tenancy.Restore(ctx)
	if err != nil {
		return err
	}
	// ...
}
```

Custom workers can read a payload's tenant with `tenancy.TenantOfPayload(payload)`.
