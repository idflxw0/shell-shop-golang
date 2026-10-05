# Task 01 — Repo skeleton & Go module

**Priority:** 01 · **Owner:** Both · **Block:** 0 · **Status:** done
**Blocked by:** none

## Goal
Create the module, the folder tree, and the ignore rules so both devs can start committing in parallel.

## Depends on
- nothing

## Scope
- [x] `go mod init <module path>` with `go 1.27` ✅ 2026-10-05
- [x] Create empty packages: `cmd/server`, `cmd/client`, `cmd/admin`, `internal/{config,store,domain,id,api,auth,mail,apiclient,ssh}`, `internal/tui/{client,admin}` ✅ 2026-10-05
- [x] Each package gets a `doc.go` or a stub so `go build ./...` succeeds ✅ 2026-10-05
- [x] `migrations/` and `postgres/` directories ✅ 2026-10-05
- [x] `.gitignore`: add `.cache/`, `.config/`, `/server`, `/client`, `/admin`, `*.zip` (keep existing entries incl. `.env`) ✅ 2026-10-05
- [x] `README.md` stub pointing at `docs/` ✅ 2026-10-05

## Done when
- `docker compose exec go go build ./...` succeeds (once [Task 02](02-docker-infrastructure.md) gives the container) — until then `go build ./...` on any machine with Go 1.27.
- `git status` is clean except intended files.

## Notes / gotchas
- Module path: match the repo (e.g. `github.com/<group>/<repo>`), it only matters for internal imports — pick once, don't change it later.
- Do **not** add cobra/viper for the `cmd/*` entrypoints — stdlib `flag` only.
