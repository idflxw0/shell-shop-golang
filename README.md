# shell-shop-golang

CLI e-commerce platform in Go: a `net/http` API backed by PostgreSQL, with client and admin terminal UIs (Charmbracelet) also reachable over SSH.

> Work in progress. Full setup and usage instructions will come with the delivery (Task 21).

## Documentation

Everything is in [`docs/`](docs/README.md): overview, decisions, architecture, domain model, API contract, database schema, and the numbered task list.

## Quick start

Requires Docker and `make` only; every `go` command runs in the container.

```sh
make up      # start go + database + mailpit
make build   # compile all packages
make help    # list every shortcut
```

### Make targets

| Target | Description |
| --- | --- |
| `make up` / `make down` | Start / stop the compose services (database data is kept) |
| `make ps` / `make logs` | Container status / follow logs (`SERVICE=go` to target one) |
| `make sh` | Shell inside the `go` container |
| `make version` | Go version inside the container |
| `make fmt` / `make vet` | Format / static checks |
| `make test` / `make cover` | Run the tests / with coverage |
| `make build` / `make tidy` | Compile all packages / sync `go.mod` |
| `make run-server` | Run the HTTP API |
| `make seed` | Create the administrator (`ADMIN_EMAIL` / `ADMIN_PASSWORD`) and the demo products (safe to re-run) |
| `make run-client` / `make run-admin` | Run the client / admin TUI |
| `make db` | Open `psql` on the dev database |

Anything else can be run with:

```sh
make go ARGS="test ./internal/repository"
```

Without `make`:

```sh
docker compose up -d
docker compose exec go go build ./...
```
