# Tenants & domains

Tenants live in the central database's `tenants` table, and their hostnames in
`domains`. The schema is shared with the Laravel Rust package:

| `tenants` | |
|---|---|
| `id` | string, primary key |
| `data` | JSON, nullable: the tenant's attributes |
| `created_at`, `updated_at` | timestamps |

| `domains` | |
|---|---|
| `id` | big integer, primary key |
| `domain` | string, unique: a full host (`acme.com`) or a subdomain label (`acme`) |
| `tenant_id` | string, foreign key to `tenants.id`, cascades on delete |
| `created_at`, `updated_at` | timestamps |

## The service

`tenancy.From(ctx)` returns the package's service anywhere you have a request
or a context.

```go
t := tenancy.From(r)

acme, err := t.Create(r, tenancy.NewTenant{
	ID:      "acme",                         // empty: a UUIDv7
	Data:    map[string]any{"plan": "pro"},
	Domains: []string{"acme.com", "acme"},
})
acme, err = t.Find(r, "acme")
acme, err = t.FindByDomain(r, "acme.com")
all, err := t.All(r)                         // excludes pending tenants
some, err := t.Select(r, []string{"acme", "globex"})
err = t.Update(r, acme)
err = t.Delete(r, "acme")                    // and its database
domain, err := t.AddDomain(r, "acme", "acme.org")
err = t.RemoveDomain(r, "acme.org")
```

Tenant IDs must match `^[A-Za-z0-9_-]{1,190}$`; another ID fails with a
`*tenancy.InvalidIDError` (a 422). A missing tenant matches
`errors.Is(err, tenancy.ErrTenantNotFound)` and is a
`*tenancy.NotFoundError`, which renders as a 404.

## Storage and IDs

Tenants are loaded and saved through `Config.Repository`
(`tenancy.TenantRepository`), by default the central tables above. Wrap it to
cache lookups, or replace it with your own store:

```go
cfg.Repository = tenant.Cached(tenant.DatabaseRepository{}, time.Minute)
```

Tenants created without an ID get one from `Config.IDGenerator`, by default
a UUIDv7:

```go
cfg.IDGenerator = tenant.IDGeneratorFunc(func(ctx context.Context) (string, error) {
	return "t" + strconv.FormatInt(time.Now().UnixNano(), 36), nil
})
```

`tenant.Status` (`tenancy.TenantStatus`) tells active, pending, and
maintenance tenants apart: `acme.Status()`.

## Data

`data` holds anything you want to know about a tenant:

```go
acme.Set("plan", "enterprise")
plan := acme.String("plan")
trial, ok := acme.Bool("trial")
value, ok := acme.Get("seats")

var settings struct{ Plan string `json:"plan"` }
err := acme.Decode(&settings)
```

Keys that start with `tenancy_` are the package's own:
`tenancy_db_name`, `tenancy_db_connection`, `tenancy_db_username`,
`tenancy_db_password`, `tenancy_db_host`, `tenancy_db_url`,
`tenancy_create_database`, `tenancy_maintenance_mode`, and
`tenancy_pending_since`. See [Tenant databases](/database/).

## The current tenant

```go
tenant, ok := tenancy.Current(r)   // the tenant of this request, if any
id := tenancy.ID(r)                // "" outside a tenant
tenant = tenancy.MustCurrent(r)    // panics outside a tenant
if tenancy.Initialized(r) { /* ... */ }
```

Templates get `tenant` and `tenantID` functions.
