# Task 21 — Tests, polish, seed, README, ZIP

**Priority:** 21 · **Owner:** Both · **Block:** 6 · **Status:** in progress (code, tests and README done 2026-11-27; delivery steps left)
**Blocked by:** all previous

## Goal
Make it defensible and package the deliverable.

## Depends on
- everything

## Scope
### Tests
- [x] `internal/domain`: status state machine (`TestCanTransitionCoversEveryPair`, `TestValidateStatusChange`), `ValidateCard` (number length, expiry, CVC; no Luhn check by decision), and the half-up TTC rounding, which the database computes and `productRepository_test.go` checks ✅ audited 2026-11-27
- [x] `internal/id`: format + uniqueness (`TestNewFormatAndPrefix`, `TestNewIsRandomEnough`) ✅ (from [Task 09](09-business-id-generator.md))
- [x] `internal/domain`: cart total (`TestCartTotalTTC`) ✅
- [x] `internal/repository`: migration runner applies once and is idempotent (against the test DB) — **new** `store_test.go`: applied in filename order, a second run applies nothing and does not replay a file, a failing file is not recorded and later files are not applied, the real migrations are recorded once ✅ 2026-11-27
- [x] `go test ./...` green in the container (13 packages) ✅

### Polish
- [x] Consistent lipgloss styling across both TUIs (shared `internal/tui/ui`); every API error shows in a banner (tests per screen) ✅
- [x] `seed` produces a demo-ready dataset (admin + 11 products in several categories, safe to re-run) ✅
- [x] Server logs are clean and useful (no card data, no tokens): audited every `log` call; the confirmation codes were printed in clear and no longer are, with a test ✅ 2026-11-27

### Docs / delivery
- [x] `README.md`: what it is, architecture diagram/summary, prerequisites (Docker only), `docker compose up`, run server / client / admin, `seed`, env vars, SSH ports, how to run tests
- [x] Finalise [02-decisions.md](../02-decisions.md) (B1/B2 recorded; record the B3 answer)
- [ ] [07-team-and-delivery.md](../07-team-and-delivery.md) demo script rehearsed and timed
- [x] Build the ZIP: `make dist` (from `git ls-files`, so the ignored `.env`, `.ssh/`, `.cache/`, `.config/` and binaries are never included) — **run it again after the final commit** ✅ 2026-11-27
- [x] Verify (partly): the ZIP extracted into a fresh folder, with an empty Go cache and no `.env`, builds, vets and passes all 13 test packages in a throwaway container on the project network; `compose.yaml` from the archive validates. A full `docker compose up` from the archive was **not** run, because its ports would collide with the running stack: do it once at the end, on a stopped stack ✅ 2026-11-27

## Done when
- Demo script runs start-to-finish in one sitting, within the soutenance time budget
- ZIP unzips and builds clean on a Docker-only machine
- ZIP uploaded to MyGES

## Notes / gotchas
- Don't gold-plate tests — the six above cover the risky logic and give solid defense answers.
- Double-check the ZIP does **not** contain `.env`, `postgres_data`, or built binaries.
- If short on time, cut TUI polish before cutting the tests above.

## Progress notes
- 2026-11-27: removed `GET /admin/ping`; `.env.example` and the architecture doc no longer list `APP_BASE_URL` (the code never read it); README rewritten (getting started, ports, keys, configuration, tests, layout, design choices, troubleshooting) and checked against the code (card numbers are 13 to 19 digits, PBKDF2 210,000 iterations, ...).
- Left: the demo rehearsal with a stopwatch (docs/07), the final commit, `make dist`, the full `docker compose up` check on a stopped stack, the upload to MyGES.

