# Task 08 — Role middleware & seed-admin command

**Priority:** 08 · **Owner:** Dev B · **Block:** 1 · **Status:** not started
**Blocked by:** [Task 04](04-auth-schema-hashing-sessions.md)

## Goal
Admin gating on routes, and a repeatable way to get a working admin + demo data.

## Depends on
- [Task 04](04-auth-schema-hashing-sessions.md) (users), [Task 03](03-app-bootstrap.md) (server wiring)

## Scope
- [ ] `internal/handler`: `requireAdmin` middleware — expects `authMiddleware` ran first, `403` unless `user.Role == "admin"`
- [ ] `cmd/server seed` subcommand (`flag`-dispatched):
  - [ ] upsert an admin from `ADMIN_EMAIL` / `ADMIN_PASSWORD`, `confirmed=true`, `role=admin`
  - [ ] insert ~10 sample products across 3–4 categories with varied prices (idempotent: skip if a product `business_id`/name already present, or `TRUNCATE`+reinsert behind a `--reset` flag)
- [ ] Document `seed` in the README stub

## Done when
- `docker compose exec go go run ./cmd/server seed` creates the admin and products
- Admin can `POST /auth/login` and reach an `/admin/...` route (add a temporary ping route or wait for [Task 11](11-product-endpoints.md))
- A client token on an `/admin/...` route → `403`
- Re-running `seed` doesn't duplicate data

## Notes / gotchas
- `seed` shares the config + store setup with the server — factor a small `bootstrap()` so both paths reuse it.
- Sample products should make the search demo good: distinct names, categories, and a couple with round TTC values so "recherche par prix TTC" is easy to show.
