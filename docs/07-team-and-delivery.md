# 07 — Team & delivery

## Two-person split

| | **Dev A — server & domain** | **Dev B — data & infra** |
|---|---|---|
| Owns | `internal/handler`, `internal/domain`, `internal/auth`, `internal/id` (logic), HTTP handlers, middleware, routing | `internal/repository` (migrations, repos, runner), `docker-compose`, `Dockerfile`, `postgres/init-db.sh`, `cmd/server seed`, `internal/mail` |
| TUI phase | `internal/tui/client` | `internal/tui/admin` |
| Shared | `internal/apiclient` (design together), `internal/ssh` (wish), tests, `README`, `docs/`, demo rehearsal, ZIP |

With only two people the "participation inégale" penalty risk is low, but:
- Both commit regularly under their own git identity.
- Both must be able to explain **every file** at the defense — the codebase is small, keep it that way.
- Pair on the two integration seams: `apiclient` and `wish`.

## Schedule (rescalable blocks)

Calendar TBD. Six ordered blocks ≈ 6 units; map a unit to a week, or compress Block 6.

| Block | Tasks | Done when |
|---|---|---|
| 0 Setup | 01–03 | `docker compose up` → server connects & migrates, `/healthz` OK |
| 1 Auth | 04–08 | register → confirm → login → reset all work via curl; mail in Mailpit |
| 2 Catalog + cart | 09–12 | curl adds products, searches by every field, round-trips a cart |
| 3 Payment + orders | 13–15 | paying a cart → immutable order; admin walks it through the lifecycle |
| 4 Admin + client wiring | 16–17 | admin user CRUD via curl; `apiclient` logs in and calls the API |
| 5 TUIs | 18–19 | client and admin stories run end-to-end in a terminal |
| 6 SSH + delivery | 20–21 | `ssh -p 2222` / `-p 2223` work; tests pass; ZIP built |

## Git hygiene

- Branch per task (`task-04-auth-schema`), PR into `main`, the other dev reviews.
- Small commits, meaningful messages, balanced between the two of you.
- `main` stays runnable (`docker compose up` + `go test ./...` green).
- `.gitignore` additions: `.cache/`, `.config/`, `/server`, `/client`, `/admin`, `*.zip`, `.env`.

## Penalties → mitigations

| Penalty | Mitigation |
|---|---|
| Code non maîtrisé / inexplicable | Small design, no over-engineering, [02-decisions.md](02-decisions.md) kept current |
| Utilisation abusive de l'IA | Write and understand the code yourselves; AI as reviewer/explainer only |
| Frameworks hors Charmbracelet | See [03-architecture.md](03-architecture.md) allowed/forbidden table; `pgx` approved by the teacher |
| Non-respect des fonctionnalités | Every user story mapped in [01-overview.md](01-overview.md); no unrequested features |
| Dépassement du temps de soutenance | Rehearse the demo script below, time it |
| Livrable absent sur MyGES | Submit the ZIP on MyGES |
| Lien Git au lieu d'un ZIP | Deliverable is a `.zip`, confirmed (B3) |
| Participation inégale | Balanced commits; both speak at the defense |

## Deliverable checklist

- [ ] `ZIP` archive (not a git link), uploaded to **MyGES**
- [ ] Contains: `cmd/`, `internal/`, `migrations/`, `postgres/`, `docs/`, `Dockerfile`, `compose.yaml`, `.env.example`, `README.md`, `go.mod`, `go.sum`
- [ ] Excludes: `.cache/`, `.config/`, built binaries, real `.env`
- [ ] `README.md`: architecture summary, how to run (`docker compose`), how to seed, env vars, SSH ports
- [ ] `docker compose up` works from a clean checkout
- [ ] `go test ./...` green
- [ ] Unzips and builds on a machine that only has Docker

## Demo script (rehearse this)

1. `docker compose up -d`, then `docker compose exec go go run ./cmd/server` — show migrations + seed.
2. Client terminal: register → show code in Mailpit → confirm → login.
3. Search a product by name, then by prix TTC.
4. Add 2 products to cart, change a quantity, show total TTC.
5. Pay → show the new `CMD-…` order in history with status `payé`.
6. Admin terminal: login → change that order to `en cours de livraison` → `livré`.
7. Admin: create an order for another user without a cart.
8. Admin: create / confirm / delete a user.
9. Repeat step 2–5 over `ssh -p 2222 localhost`; repeat step 6 over `ssh -p 2223 localhost`.
