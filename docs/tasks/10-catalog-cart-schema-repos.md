# Task 10 — Catalog & cart: schema & repos

**Priority:** 10 · **Owner:** Dev B · **Block:** 2 · **Status:** done
**Blocked by:** [Task 03](03-app-bootstrap.md), [Task 09](09-business-id-generator.md)

## Goal
The data layer for products and carts.

## Depends on
- [Task 03](03-app-bootstrap.md), [Task 09](09-business-id-generator.md)

## Scope
- [x] `migrations/0002_catalog.sql` — `products` (with the `price_ttc_cents` GENERATED column), `carts`, `cart_items`; indexes on `products(category)` and `products(price_ttc_cents)` — see [06-database-schema.md](../06-database-schema.md) — now `internal/repository/migrations/0002_catalog.sql` (embedded; the path in the original task text predates the move) ✅ 2026-11-22
- [x] `internal/repository`: `ProductRepo` — `create(p)`, `byBusinessID`, `search(params)` (see [Task 11](11-product-endpoints.md) for the query), `getForOrderSnapshot(ids)` — `Create` generates the `PDT-` id and retries on a `products_business_id_key` collision (`maxIDAttempts` = 5); `FindByID`, `FindByBusinessID`, `FindByName`, `FindByIDs`, `Search` (dynamic `WHERE` with numbered placeholders; `ILIKE` input is escaped so `%` and `_` are literal; a numeric `q` also matches HT/TTC price; results ordered by name, capped at 200). Interface in `domain/productRepository.go` ✅ 2026-11-22
- [x] `internal/repository`: `CartRepo` — `getOrCreate(userID)` (assigns `BSK-` id), `withItems(cartID)`, `upsertItem(cartID, productID, qty)`, `setItemQty`, `removeItem`, `clear(cartID)`, `rotateBusinessID(cartID)` (new `BSK-` id after payment) — `GetOrCreate` (`INSERT … ON CONFLICT (user_id) DO NOTHING` then `SELECT`, with the BSK- retry), `WithItems`, `AddItem` (upsert that accumulates; a missing product is `ErrNotFound` via the foreign-key violation), `SetItemQty` (≤ 0 removes, missing line is `ErrNotFound`), `RemoveItem` (idempotent), `Clear`, `RotateBusinessID`. Interface in `domain/cartRepository.go` ✅ 2026-11-22
- [x] `internal/domain`: `Cart.TotalTTC()` helper (sum of `unit_ttc * qty`) — plus `CartItem.LineTTC()` and a unit test ✅ 2026-11-22

## Done when
- `0002` applies on main + test DB ✅ (dev DB by `make seed`, test DB by every repository test)
- Integration tests: insert a product and read back a correct `price_ttc_cents`; get-or-create a cart is idempotent; upsert item then change qty then remove works ✅ `productRepository_test.go`, `cartRepository_test.go` (also search, errors, clear, rotate)

## Notes / gotchas
- The generated column means the app never writes `price_ttc_cents` — only `price_ht_cents`.
- `getOrCreate` must be safe under the `carts.user_id` UNIQUE constraint (use `INSERT ... ON CONFLICT (user_id) DO NOTHING` then `SELECT`).
- `cart_items` upsert: `INSERT ... ON CONFLICT (cart_id, product_id) DO UPDATE SET qty = cart_items.qty + EXCLUDED.qty`.
- Shared helpers in `internal/repository/pgerrors.go`: `isUniqueViolation(err, constraint)` and `isForeignKeyViolation(err)` read the SQLSTATE through a `SQLState() string` method, so the pgx error type is never imported. `UserRepo` uses them too.
- `newTestDB` now truncates `users, products` (cascading to sessions, codes, carts and cart items).
