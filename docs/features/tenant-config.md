# Tenant config

Laravel Go reads its config once, for the whole application, so the package
can't swap config values per request. Read per-tenant settings from the
tenant's data instead, with a fallback:

```go
from := tenancy.Setting(r, "mail_from_address", cfg.Mail.From.Address)
seats := tenancy.Setting(r, "seats", 5)
```

`Setting` returns the fallback outside a tenant, when the key is missing, or
when the value doesn't fit the fallback's type. Set values with
`tenant.Set(key, value)` and `t.Update(ctx, tenant)`.
