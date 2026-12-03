// Package lifecycle runs what happens to a tenant's database when the
// tenant is created or deleted: create it, migrate it, seed it, and delete
// it.
//
// Each [Step] has a [Job], one file each, that a [Pipeline] runs in order.
// The [Runner] holds what the jobs need (the tenant databases, the
// migrations, the seeders) and does the work, dispatching the database
// events around each step. A pipeline runs during the request that creates
// or deletes the tenant ([Sync]) or in a queued job ([Queued], with
// TENANCY_QUEUE_LIFECYCLE=true).
//
// Add a step of your own, such as creating a billing customer, by
// implementing Job and listing it in tenancy.Config.ExtraSetUpJobs or
// ExtraDeleteJobs. A job of a built-in step replaces that step's job.
package lifecycle
