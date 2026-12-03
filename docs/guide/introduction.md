# Introduction

Laravel Go Multitenancy turns a [Laravel Go](https://laravel.com/go/docs) application
into a multi-tenant one: many customers (tenants), each with their own data,
served by one deployment. It follows the ideas of
[stancl/tenancy](https://tenancyforlaravel.com) for PHP, rewritten for Laravel Go.

::: warning Beta
Laravel Go is 0.x, and so is this package. Expect breaking changes before 1.0.
This is a community package, not affiliated with or endorsed by Laravel.
:::

## The idea: automatic tenancy

Most multi-tenant code goes wrong in the same way: somewhere, someone forgets
a `where tenant_id = ?`. This package removes the need to remember. When a
request reaches a tenant route, the package identifies the tenant and binds
everything Laravel Go lets it bind to the request's context:

- the **database connection**, so models, the query builder, raw `db` calls,
  and transactions use the tenant's database;
- the **cache**, so keys are prefixed and flushing forgets only the tenant's keys;
- the **queue**, so jobs dispatched from the request run in the tenant later;
- the **log context**, so every line carries `tenant=<id>`.

Your handlers stay ordinary Laravel Go handlers. Where Laravel Go doesn't
expose a hook (disks, named cache stores, config), the package gives you a
one-line helper and says so plainly in [What's automatic](/automatic/).

## Two ways to separate data

- **Multi-database** (default): each tenant has its own database (or
  PostgreSQL schema). Isolation comes from the connection itself.
- **Single-database**: tenants share tables with a `tenant_id` column. See
  [Single-database tenancy](/single-database).

## One design, two languages

The sibling package [laravel-rust-multitenancy](https://yousefkadah.github.io/laravel-rust-multitenancy/)
uses the same `tenants` and `domains` tables, the same `TENANCY_*` environment
variables, the same command names, and the same event names. A Go service and a
Rust service can share one central tenant registry.

Next: [Installation](/guide/installation).
