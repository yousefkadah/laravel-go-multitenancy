# Contributing

Thanks for helping. Bug reports, fixes, and features are welcome.

## Before you start

For anything larger than a small fix, open an issue first so we can agree on
the approach. This package shares its central schema, `TENANCY_*`
environment variables, command names, and event names with
[laravel-rust-multitenancy](https://github.com/yousefkadah/laravel-rust-multitenancy):
changes to any of those need a matching change there.

## Development

You need Go 1.27. Node 22 is only needed for the documentation site.

```sh
gofmt -l .          # must print nothing
go vet ./...
go test ./...       # SQLite, no services needed
```

Run the integration tests against real servers, for example with Docker:

```sh
docker run -d --name tenancy-pg -e POSTGRES_PASSWORD=secret -e POSTGRES_DB=central -p 5432:5432 postgres:17
docker run -d --name tenancy-mysql -e MYSQL_ROOT_PASSWORD=secret -e MYSQL_DATABASE=central -p 3306:3306 mysql:8

TENANCY_TEST_POSTGRES_URL='postgres://postgres:secret@127.0.0.1:5432/central?sslmode=disable' \
TENANCY_TEST_MYSQL_URL='mysql://root:secret@127.0.0.1:3306/central' \
go test ./...
```

`TENANCY_TEST_DATABASE_URL` runs the whole suite with that server as the
central database (`go test -p 1 ./...`).

The documentation site lives in `docs/`:

```sh
npm ci
npm run docs:dev
```

## Pull requests

- Add tests. A change to scoping needs a test that proves two tenants and
  the central application stay isolated.
- Update the README and the docs when behavior changes, including the
  "What's automatic" table.
- Add an entry to `CHANGELOG.md` under "Unreleased".
