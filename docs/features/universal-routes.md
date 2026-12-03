# Universal routes

Some routes should work on both sides: a pricing page, a health check, a
webhook. Wrap them in `tenancy.Universal{}`:

```go
func API(route *routing.Router, cfg *config.Config) {
	route.Middleware(tenancy.Universal{}).Get("/pricing", func(r *web.Request) *web.Response {
		if tenant, ok := tenancy.Current(r); ok {
			return web.JSON(pricingFor(tenant))
		}
		return web.JSON(defaultPricing)
	})
}
```

On a central domain the route runs centrally; on any other host it
identifies the tenant (with `InitializeTenancyByDomainOrSubdomain`, or the
middleware you set in `Universal{Identification: ...}`) and runs in it.
