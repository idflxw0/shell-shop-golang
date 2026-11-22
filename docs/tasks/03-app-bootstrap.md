# Task 03 — App bootstrap (config, DB, migrations, health)

**Priority:** 03 · **Owner:** Dev A · **Block:** 0 · **Status:** done (the `seed` stub is deferred to Task 08)
**Blocked by:** [Task 02](02-docker-infrastructure.md)

## Goal
`cmd/server` starts: loads config, connects to Postgres, runs migrations, serves `/healthz`.

## Depends on
- [Task 02](02-docker-infrastructure.md)

## Scope
- [x] `internal/config`: struct + `Load()` reading env vars via `os.Getenv` (see [03-architecture.md](../03-architecture.md) Config table); sensible dev defaults; fail fast on missing `DATABASE_URL` ✅ 2026-11-04
- [x] `internal/repository`: `Open(dsn)` → `*sql.DB` using the pgx stdlib driver (approved, B1), `db.Ping()`, pool settings (`SetMaxOpenConns`, `SetConnMaxLifetime`) ✅ 2026-11-04
- [x] `internal/repository`: `Migrate(db, fs)` — `schema_migrations` table, apply `*.sql` files in order inside a tx, record versions (see [06-database-schema.md](../06-database-schema.md)); returns the number applied ✅ 2026-11-04
- [x] Embed `internal/repository/migrations/` with `//go:embed all:migrations`; `MigrateEmbedded(db)` wraps `Migrate` using `fs.Sub` ✅ 2026-11-04
- [x] `internal/handler`: `NewRouter()` returning `*http.ServeMux` with `GET /healthz` → `{"status":"ok"}` ✅ 2026-11-04
- [x] `cmd/server/main.go`: wire config → store → migrate → `http.ListenAndServe(cfg.ListenAddr, router)` ✅ 2026-11-04
- [ ] `flag` for an optional `seed` subcommand stub — deferred, filled in [Task 08](08-role-middleware-and-seed.md)

## Done when
- `docker compose exec go go run ./cmd/server` connects, logs "migrations: 0 applied" (no files yet), listens on `:8080`
- `curl localhost:8081/healthz` (host port 8081 maps to the container's `:8080`) → `200 {"status":"ok"}`
- Re-running applies nothing new

## Notes / gotchas
- Keep the migration runner tiny (~40 lines). No goose/golang-migrate.
- `//go:embed` cannot reach outside its own package folder, so the SQL files live in `internal/repository/migrations/` (decision: embed from `store`). `all:` keeps `.gitkeep` embeddable so the build works while the folder has no `.sql` yet.
- Graceful shutdown (`signal.NotifyContext` + `srv.Shutdown`) is nice but optional at this stage.
