# Task 08 — Role middleware & seed-admin command

**Priority:** 08 · **Owner:** Dev B · **Block:** 1 · **Status:** done
**Blocked by:** [Task 04](04-auth-schema-hashing-sessions.md)

## Goal
Admin gating on routes, and a repeatable way to get a working admin + demo data.

## Depends on
- [Task 04](04-auth-schema-hashing-sessions.md) (users), [Task 03](03-app-bootstrap.md) (server wiring)

## Scope
- [x] `internal/handler`: `requireAdmin` middleware — expects `authMiddleware` ran first, `403` unless `user.Role == "admin"` — `RequireAdmin` in `internal/handler/middleware.go` (used inside `RequireAuth`): `401` without a session, `403` for a non-admin; a temporary `GET /admin/ping` route proved it until the real admin routes existed (removed 2026-11-27: `TestAdminRoutesAreGated` now checks all 9 real `/admin/...` routes against anonymous, unknown-token, customer and admin callers) ✅ 2026-11-22
- [x] `cmd/server seed` subcommand (`flag`-dispatched) — dispatch, `bootstrap()` shared with the server, and `make seed` are done ✅ 2026-11-22:
  - [x] upsert an admin from `ADMIN_EMAIL` / `ADMIN_PASSWORD`, `confirmed=true`, `role=admin` — `AuthService.EnsureAdmin` (admin username `admin`, names `Admin Shop`): creates a confirmed admin, or resets the password of an existing admin; an existing non-admin account is refused. Idempotent ✅ 2026-11-22
  - [x] insert ~10 sample products across 3–4 categories with varied prices (idempotent: skip if a product `business_id`/name already present, or `TRUNCATE`+reinsert behind a `--reset` flag) ✅ 2026-11-22 — `CatalogService.SeedSamples` creates the missing ones of 11 demo products in 4 categories, matched by name (re-running adds nothing); several have round TTC values (10000, 6000, 3000, 1200). `seed` calls it after the admin
- [x] Document `seed` in the README stub — README make-targets table (`make seed`) ✅ 2026-11-22

## Done when
- `docker compose exec go go run ./cmd/server seed` creates the admin and products ✅ (live run: 11 products created); `make seed` is the shortcut
- Admin can `POST /auth/login` and reach an `/admin/...` route (add a temporary ping route or wait for [Task 11](11-product-endpoints.md))
- A client token on an `/admin/...` route → `403` ✅ verified live (also `401` with no token, `200` for the admin)
- Re-running `seed` doesn't duplicate data ✅ admin and products (second run: 0 created)

## Notes / gotchas
- `seed` shares the config + store setup with the server — factor a small `bootstrap()` so both paths reuse it.
- Sample products should make the search demo good: distinct names, categories, and a couple with round TTC values so "recherche par prix TTC" is easy to show.
