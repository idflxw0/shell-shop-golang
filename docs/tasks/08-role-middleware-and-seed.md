# Task 08 — Role middleware & seed-admin command

**Priority:** 08 · **Owner:** Dev B · **Block:** 1 · **Status:** in progress (admin gating and admin seed done; sample products wait for the `products` table of [Task 10](10-catalog-cart-schema-repos.md))
**Blocked by:** [Task 04](04-auth-schema-hashing-sessions.md)

## Goal
Admin gating on routes, and a repeatable way to get a working admin + demo data.

## Depends on
- [Task 04](04-auth-schema-hashing-sessions.md) (users), [Task 03](03-app-bootstrap.md) (server wiring)

## Scope
- [x] `internal/handler`: `requireAdmin` middleware — expects `authMiddleware` ran first, `403` unless `user.Role == "admin"` — `RequireAdmin` in `internal/handler/middleware.go` (used inside `RequireAuth`): `401` without a session, `403` for a non-admin; a temporary `GET /admin/ping` route proves it until the real admin routes exist ✅ 2026-11-22
- [ ] `cmd/server seed` subcommand (`flag`-dispatched) — dispatch, `bootstrap()` shared with the server, and `make seed` are done ✅ 2026-11-22; the sample products are still to do:
  - [x] upsert an admin from `ADMIN_EMAIL` / `ADMIN_PASSWORD`, `confirmed=true`, `role=admin` — `AuthService.EnsureAdmin` (admin username `admin`, names `Admin Shop`): creates a confirmed admin, or resets the password of an existing admin; an existing non-admin account is refused. Idempotent ✅ 2026-11-22
  - [ ] insert ~10 sample products across 3–4 categories with varied prices (idempotent: skip if a product `business_id`/name already present, or `TRUNCATE`+reinsert behind a `--reset` flag)
- [x] Document `seed` in the README stub — README make-targets table (`make seed`) ✅ 2026-11-22

## Done when
- `docker compose exec go go run ./cmd/server seed` creates the admin and products ✅ for the admin (products later); `make seed` is the shortcut
- Admin can `POST /auth/login` and reach an `/admin/...` route (add a temporary ping route or wait for [Task 11](11-product-endpoints.md))
- A client token on an `/admin/...` route → `403` ✅ verified live (also `401` with no token, `200` for the admin)
- Re-running `seed` doesn't duplicate data ✅ for the admin

## Notes / gotchas
- `seed` shares the config + store setup with the server — factor a small `bootstrap()` so both paths reuse it.
- Sample products should make the search demo good: distinct names, categories, and a couple with round TTC values so "recherche par prix TTC" is easy to show.
