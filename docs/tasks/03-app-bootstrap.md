# Task 03 — App bootstrap (config, DB, migrations, health)

**Priority:** 03 · **Owner:** Dev A · **Block:** 0 · **Status:** not started
**Blocked by:** [Task 02](02-docker-infrastructure.md)

## Goal
`cmd/server` starts: loads config, connects to Postgres, runs migrations, serves `/healthz`.

## Depends on
- [Task 02](02-docker-infrastructure.md)

## Scope
- [ ] `internal/config`: struct + `Load()` reading env vars via `os.Getenv` (see [03-architecture.md](../03-architecture.md) Config table); sensible dev defaults; fail fast on missing `DATABASE_URL`
- [ ] `internal/store`: `Open(dsn)` → `*sql.DB` using the pgx stdlib driver (approved, B1), `db.Ping()`, pool settings (`SetMaxOpenConns`, `SetConnMaxLifetime`)
- [ ] `internal/store`: `Migrate(db, fs)` — `schema_migrations` table, apply `migrations/*.sql` in order inside a tx, record versions (see [06-database-schema.md](../06-database-schema.md))
- [ ] Embed `migrations/` with `//go:embed`
- [ ] `internal/api`: `NewRouter()` returning `*http.ServeMux` with `GET /healthz` → `{"status":"ok"}`
- [ ] `cmd/server/main.go`: wire config → store → migrate → `http.ListenAndServe(cfg.ListenAddr, router)`; `flag` for an optional `seed` subcommand stub (filled in [Task 08](08-role-middleware-and-seed.md))

## Done when
- `docker compose exec go go run ./cmd/server` connects, logs "migrations: 0 applied" (no files yet), listens on `:8080`
- `curl localhost:8080/healthz` → `200 {"status":"ok"}`
- Re-running applies nothing new

## Notes / gotchas
- Keep the migration runner tiny (~40 lines). No goose/golang-migrate.
- `//go:embed migrations/*.sql` path is relative to the file doing the embed — put it in `internal/store` and copy/embed accordingly, or embed from `main`.
- Graceful shutdown (`signal.NotifyContext` + `srv.Shutdown`) is nice but optional at this stage.
