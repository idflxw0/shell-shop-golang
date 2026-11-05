# Task 21 — Tests, polish, seed, README, ZIP

**Priority:** 21 · **Owner:** Both · **Block:** 6 · **Status:** not started
**Blocked by:** all previous

## Goal
Make it defensible and package the deliverable.

## Depends on
- everything

## Scope
### Tests
- [ ] `internal/domain`: TTC rounding (incl. `.5` cases), status state machine (all allowed + a rejected), `ValidateCard` (Luhn pass/fail, expiry, CVC)
- [ ] `internal/id`: format + uniqueness (from [Task 09](09-business-id-generator.md))
- [ ] `internal/domain`: cart total
- [ ] `internal/repository`: migration runner applies once and is idempotent (against the test DB)
- [ ] `go test ./...` green in the container

### Polish
- [ ] Consistent lipgloss styling across both TUIs; every error path shows a banner, no panics
- [ ] `seed` produces a demo-ready dataset (admin + varied products)
- [ ] Server logs are clean and useful (no card data, no tokens)

### Docs / delivery
- [ ] `README.md`: what it is, architecture diagram/summary, prerequisites (Docker only), `docker compose up`, run server / client / admin, `seed`, env vars, SSH ports, how to run tests
- [ ] Finalise [02-decisions.md](../02-decisions.md) (B1/B2 recorded; record the B3 answer)
- [ ] [07-team-and-delivery.md](../07-team-and-delivery.md) demo script rehearsed and timed
- [ ] Build the ZIP: `git archive` or `zip -r`, excluding `.git` (optional), `.cache/`, `.config/`, binaries, `.env`
- [ ] Verify: unzip into a fresh dir with only Docker installed → `docker compose up` + `go test ./...` both work

## Done when
- Demo script runs start-to-finish in one sitting, within the soutenance time budget
- ZIP unzips and builds clean on a Docker-only machine
- ZIP uploaded to MyGES

## Notes / gotchas
- Don't gold-plate tests — the six above cover the risky logic and give solid defense answers.
- Double-check the ZIP does **not** contain `.env`, `postgres_data`, or built binaries.
- If short on time, cut TUI polish before cutting the tests above.
