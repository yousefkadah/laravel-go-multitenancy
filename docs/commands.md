# Console commands

| Command | |
|---|---|
| `tenancy:install` | create `routes/tenant.go` and `database/migrations/tenant`, add settings to `.env.example` |
| `tenants:list [--pending]` | tenants with their domains and status |
| `tenants:create [ID] [--domain=…] [--data='{…}']` | create a tenant and run its lifecycle |
| `tenants:delete ID… [--force]` | delete tenants, their domains, and their databases |
| `tenants:migrate [--fresh] [--seed]` | run tenant migrations (creating missing databases) |
| `tenants:migrate-fresh [--seed]` | drop every table of tenant databases and migrate |
| `tenants:rollback [--step=N]` | undo the last migration batches with `Config.TenantRollbacks` |
| `tenants:seed [--class=a,b]` | run tenant seeders |
| `tenants:run COMMAND [ARGS…]` | run any console command once per tenant, inside the tenant |
| `tenants:down [--message] [--retry] [--secret] [--allow=ips]` | put tenants in maintenance mode |
| `tenants:up` | take them out |
| `tenants:pending-create [--count=N]` | top the pending pool up to N |
| `tenants:pending-clear [--older-than=72h]` | delete pending tenants |
| `tenants:domains [ID] [--add=…] [--remove=…]` | list, add, or remove domains |
| `tenants:queue-work [CONNECTION] [flags]` | a queue worker that runs each job in its tenant |

## Choosing tenants

Commands that run per tenant take:

- `--tenants=acme,globex`: only these tenants (default: every tenant except
  pending ones);
- `--skip-failing`: keep going when a tenant fails, and report the failures
  at the end (the command still exits with status 1);
- `--parallel=N`: run N tenants at a time.

## Running any command per tenant

`tenants:run` runs one of your own commands, or one of Laravel's, inside each
tenant. The command doesn't need to know about tenants:

```sh
go run . tenants:run users:prune --days=30
go run . tenants:run --tenants=acme cache:clear
```

Flags before the command name belong to `tenants:run`; everything after it
goes to the command.
