# Security

Tenant isolation is the point of this package, so isolation bugs are
security bugs: one tenant reading or writing another tenant's data, cache
values, files, or jobs, or a request reaching a tenant it shouldn't.

Please report vulnerabilities privately through GitHub's
[security advisories](https://github.com/yousefkadah/laravel-go-multitenancy/security/advisories/new)
instead of a public issue. Include the package version, the database driver,
and steps to reproduce. You should get a reply within a week.

Only the latest 0.x release gets security fixes.
