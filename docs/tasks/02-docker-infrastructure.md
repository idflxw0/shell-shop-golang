# Task 02 — Docker infrastructure

**Priority:** 02 · **Owner:** Dev B · **Block:** 0 · **Status:** done
**Blocked by:** [Task 01](01-repo-skeleton.md)

## Goal
A `docker compose` stack that gives Postgres, Mailpit, and a Go dev container, so `go` never runs on the host.

## Depends on
- [Task 01](01-repo-skeleton.md)

## Scope
- [x] Keep the base `Dockerfile` (`golang:1.27.0-alpine3.24`, non-root `go` user, uid/gid 1000) ✅ 2026-10-05
- [x] Rewrite `compose.yaml` with services: ✅ 2026-10-05
  - [x] `database` (service name; hostname `database` inside the network) — `postgres:17-alpine`; `POSTGRES_USER/PASSWORD/DB` + `POSTGRES_DB_TEST` env with `:-` fallbacks; `pg_isready` healthcheck; named volume `postgres_data`; host port `5433` → container `5432` ✅ 2026-10-05
  - [x] `mailpit` — `axllent/mailpit`; ports `1025` (SMTP) + `8025` (web UI) ✅ 2026-10-05
  - [x] `go` — `build: .`; `user: go`; `working_dir: /home/go`; bind-mount `.:/home/go`; `tty: true`; `stdin_open: true`; `depends_on: db (service_healthy)`; **publish ports `8080` (API), `2222` (SSH client), `2223` (SSH admin)** so the host can reach the API and `ssh -p 2222 localhost` works ✅ 2026-10-05
  - [x] dedicated bridge network ✅ 2026-10-05
- [x] `postgres/init-db.sh` mounted into `/docker-entrypoint-initdb.d/` — `CREATE DATABASE "${POSTGRES_DB_TEST}"` ✅ 2026-10-05
- [x] `.env.example` with every var from [03-architecture.md](../03-architecture.md) (Config table) ✅ 2026-10-05
- [x] Model conventions on `pnz/vauban/docker/docker-compose.dev.yml` (already in this account) ✅ 2026-10-05

## Done when
- `docker compose up -d` → `db` reports healthy, Mailpit UI reachable at `http://localhost:8026` (container port 8025)
- `docker compose exec go sh` opens a shell; `go version` prints 1.27
- `docker compose port go 8080`, `2222`, `2223` all show published mappings
- `psql` inside `db` shows both the main and the `_test` database

## Notes / gotchas
- Compose file name stays `compose.yaml` (Docker picks it up automatically).
- Don't publish secrets — `.env` stays git-ignored, only `.env.example` is committed.
- The `go` service is a dev box, not a build/ship image. No `CMD`/entrypoint needed.
