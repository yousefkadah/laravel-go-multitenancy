// Package bootstrapper makes parts of the application tenant-aware when
// tenancy initializes: each [Bootstrapper] returns a copy of the context
// scoped to the tenant, and a [Reverter] undoes its scope when tenancy
// ends.
//
// There is one file per built-in [Kind]: database (the tenant's
// connection), cache (a key prefix through the package's cache store),
// filesystem (a directory per tenant on every disk), queue (the tenant's
// ID travels with queued jobs), session (sessions stay with the tenant
// that started them), redis (a key prefix for your own Redis keys), log
// (log lines carry the tenant), and url (links to the tenant's domain).
//
// Add your own by implementing Bootstrapper and listing it in
// tenancy.Config.ExtraBootstrappers. One whose Kind is a built-in kind
// replaces that built-in.
package bootstrapper
