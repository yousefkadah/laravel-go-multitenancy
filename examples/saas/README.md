# Example: notes for teams

A domain-based multi-tenant app built with
[laravel-go-multitenancy](../../README.md). Companies sign up on the central
site (`localhost`) and get their own workspace at `<company>.localhost`, each
with its own SQLite database. The handlers and the queued job never mention
tenants.

```sh
cp .env.example .env
go run . key:generate
go run . migrate --force
go run . serve           # http://localhost:8000
go run . tenants:queue-work   # in another terminal
```

Sign up as `acme`, and you land on `http://acme.localhost:8000`. Most
browsers resolve `*.localhost` to your machine without any setup.

```sh
go test ./...
```
