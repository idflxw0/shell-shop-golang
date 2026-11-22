# Task 12 — Cart endpoints

**Priority:** 12 · **Owner:** Dev A · **Block:** 2 · **Status:** done
**Blocked by:** [Task 10](10-catalog-cart-schema-repos.md), [Task 05](05-register-login-logout.md)

## Goal
View and mutate the caller's single cart; always return the recomputed cart.

## Depends on
- [Task 10](10-catalog-cart-schema-repos.md) (CartRepo), [Task 05](05-register-login-logout.md) (auth middleware)

## Scope
- [x] `GET /cart` → `200 Cart` (auto-creates an empty cart if none) — `CartService.Get` (get-or-create, then load the items) ✅ 2026-11-22
- [x] `POST /cart/items` `{product_id, qty}` → `qty >= 1`, product must exist → upsert → `200 Cart` — `qty` must be 1–99 per request (`400`), unknown product → `404`; repeated adds accumulate ✅ 2026-11-22
- [x] `PATCH /cart/items/{product_id}` `{qty}` → `qty <= 0` removes the line, else set → `200 Cart` — `qty ≤ 0` removes the line, `qty > 99` → `400`, a line that is not in the cart → `404`, a non-numeric id → `400` ✅ 2026-11-22
- [x] `DELETE /cart/items/{product_id}` → `200 Cart` — idempotent ✅ 2026-11-22
- [x] Every response includes `total_ttc_cents` and the `BSK-` `business_id` — `toCartResponse` recomputes `total_ttc_cents` and each `line_ttc_cents`; an empty cart returns `items: []` ✅ 2026-11-22
- [x] `touch` `carts.updated_at` on every mutation — done in `CartRepo` (`touch` after every mutation) ✅ 2026-11-22

## Done when
- curl: add 2 products, bump one qty, remove the other → totals correct at each step ✅ verified live (30000 → 34800 → 14800 → 10000 → 0)
- Cart is per-user: a second user's token sees an independent cart ✅ verified live (different `BSK-` ids)
- Adding a non-existent `product_id` → `400`/`404` ✅ `404`

## Notes / gotchas
- Recompute the total from `products.price_ttc_cents` on read — never store a cart total.
- "Livraison toujours gratuite" → there is simply no shipping field; don't add one.
- Keep line objects consistent with [05-api-contract.md](../05-api-contract.md) (`unit_ttc_cents`, `line_ttc_cents`).
- Handlers: `internal/handler/cart.go` (`CartHandler`, declares the small `cartService` interface); the routes use `authed(...)`/`admin(...)` wrappers in `NewRouter`. `/cart/pay` is Task 14.
- Per-line quantity is capped per request (99), not cumulatively.
