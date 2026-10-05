# Task 12 — Cart endpoints

**Priority:** 12 · **Owner:** Dev A · **Block:** 2 · **Status:** not started
**Blocked by:** Task 10, Task 05

## Goal
View and mutate the caller's single cart; always return the recomputed cart.

## Depends on
- Task 10 (CartRepo), Task 05 (auth middleware)

## Scope
- [ ] `GET /cart` → `200 Cart` (auto-creates an empty cart if none)
- [ ] `POST /cart/items` `{product_id, qty}` → `qty >= 1`, product must exist → upsert → `200 Cart`
- [ ] `PATCH /cart/items/{product_id}` `{qty}` → `qty <= 0` removes the line, else set → `200 Cart`
- [ ] `DELETE /cart/items/{product_id}` → `200 Cart`
- [ ] Every response includes `total_ttc_cents` and the `BSK-` `business_id`
- [ ] `touch` `carts.updated_at` on every mutation

## Done when
- curl: add 2 products, bump one qty, remove the other → totals correct at each step
- Cart is per-user: a second user's token sees an independent cart
- Adding a non-existent `product_id` → `400`/`404`

## Notes / gotchas
- Recompute the total from `products.price_ttc_cents` on read — never store a cart total.
- "Livraison toujours gratuite" → there is simply no shipping field; don't add one.
- Keep line objects consistent with `docs/05-api-contract.md` (`unit_ttc_cents`, `line_ttc_cents`).
