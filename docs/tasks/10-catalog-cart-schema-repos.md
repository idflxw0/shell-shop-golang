# Task 10 — Catalog & cart: schema & repos

**Priority:** 10 · **Owner:** Dev B · **Block:** 2 · **Status:** not started
**Blocked by:** [Task 03](03-app-bootstrap.md), [Task 09](09-business-id-generator.md)

## Goal
The data layer for products and carts.

## Depends on
- [Task 03](03-app-bootstrap.md), [Task 09](09-business-id-generator.md)

## Scope
- [ ] `migrations/0002_catalog.sql` — `products` (with the `price_ttc_cents` GENERATED column), `carts`, `cart_items`; indexes on `products(category)` and `products(price_ttc_cents)` — see [06-database-schema.md](../06-database-schema.md)
- [ ] `internal/repository`: `ProductRepo` — `create(p)`, `byBusinessID`, `search(params)` (see [Task 11](11-product-endpoints.md) for the query), `getForOrderSnapshot(ids)`
- [ ] `internal/repository`: `CartRepo` — `getOrCreate(userID)` (assigns `BSK-` id), `withItems(cartID)`, `upsertItem(cartID, productID, qty)`, `setItemQty`, `removeItem`, `clear(cartID)`, `rotateBusinessID(cartID)` (new `BSK-` id after payment)
- [ ] `internal/domain`: `Cart.TotalTTC()` helper (sum of `unit_ttc * qty`)

## Done when
- `0002` applies on main + test DB
- Integration tests: insert a product and read back a correct `price_ttc_cents`; get-or-create a cart is idempotent; upsert item then change qty then remove works

## Notes / gotchas
- The generated column means the app never writes `price_ttc_cents` — only `price_ht_cents`.
- `getOrCreate` must be safe under the `carts.user_id` UNIQUE constraint (use `INSERT ... ON CONFLICT (user_id) DO NOTHING` then `SELECT`).
- `cart_items` upsert: `INSERT ... ON CONFLICT (cart_id, product_id) DO UPDATE SET qty = cart_items.qty + EXCLUDED.qty`.
