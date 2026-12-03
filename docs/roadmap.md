# Roadmap & changelog

## Roadmap

- **Resource syncing** between central records and tenant copies.
- **PostgreSQL row-level security** for single-database tenancy, with a
  `tenants:rls` command that generates policies for tenant-owned tables.
- **Permission-controlled database users**: a MySQL or PostgreSQL user per
  tenant, created with its database.
- **Broadcasting channel and search index prefixes.**
- **Tenant-aware disks and named cache stores**, if Laravel Go adds hooks
  for them, so `storage.From(ctx)` needs no helper.
- **Parallel testing** helpers.

Ideas and pull requests are welcome on
[GitHub](https://github.com/yousefkadah/laravel-go-multitenancy).

## Changelog

### 0.1.0 — 2026-12-03

First release, for `go.laravel.com` v0.1.

- `tenancy.Install`, tenants with custom or UUIDv7 IDs, JSON data, and domains.
- One folder per concern behind a single root import; typed enums, errors for
  `errors.Is`/`errors.As`, and an interface plus registry per extension point
  (see [Architecture & extending](/architecture)).
- Identification by domain, subdomain, path, request data, and Origin header;
  central domains, guards, universal routes, early identification, cached
  resolvers, tenant-aware `TrustHosts`.
- Bootstrappers: database, cache, filesystem, queue, redis, session, log,
  url, and your own.
- Database managers: SQLite, PostgreSQL (database or schema), MySQL, MariaDB.
- Lifecycle pipelines, sync or queued, with steps of your own and the full
  event set.
- `tenants:queue-work` and `TenantAware`.
- Single-database tenancy helpers and tenant-scoped validation rules.
- All `tenancy:*` and `tenants:*` commands.
- Impersonation, tenant assets, maintenance mode, pending tenants, tenant
  URLs, `Setting`.
- `tenancytest` helpers.
