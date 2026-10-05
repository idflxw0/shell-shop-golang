# shell-shop-golang

CLI e-commerce platform in Go: a `net/http` API backed by PostgreSQL, with client and admin terminal UIs (Charmbracelet) also reachable over SSH.

> Work in progress. Full setup and usage instructions will come with the delivery (Task 21).

## Documentation

Everything is in [`docs/`](docs/README.md): overview, decisions, architecture, domain model, API contract, database schema, and the numbered task list.

## Quick start

Requires Docker only; every `go` command runs in the container.

```sh
docker compose up -d
docker compose exec go go build ./...
```
