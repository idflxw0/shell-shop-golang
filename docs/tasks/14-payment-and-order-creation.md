# Task 14 — Payment: card validation + order creation

**Priority:** 14 · **Owner:** Dev A · **Block:** 3 · **Status:** done
**Blocked by:** [Task 12](12-cart-endpoints.md), [Task 13](13-orders-schema-repos-state-machine.md)

## Goal
Pay the caller's cart: validate card details (format only), snapshot the cart into an immutable order, empty the cart.

## Depends on
- [Task 12](12-cart-endpoints.md) (cart), [Task 13](13-orders-schema-repos-state-machine.md) (OrderRepo + state machine)

## Scope
- [x] `internal/domain`: `ValidateCard(number, expMonth, expYear, cvc, now)` — number 13–19 digits (spaces and dashes removed first), month 1–12, 4-digit year, not expired (valid through the end of the expiry month), CVC 3–4 digits. **The Luhn check was dropped on purpose**: the subject only asks to be able to enter the card number, expiry and CVC (no Stripe, no real payment), and a strict checksum could reject a number typed in front of the teacher. Hand-rolled, `now` is a parameter so tests do not depend on the date, error messages never echo the card details ✅ 2026-11-23
- [x] `POST /cart/pay` `{card_number, exp_month, exp_year, cvc}`: — `OrderHandler.Pay` (`internal/handler/order.go`), route `POST /cart/pay` behind `RequireAuth`; `service.OrderService.Pay` (`internal/service/order.go`) ✅ 2026-11-23
  - [x] load cart with items; `400` if empty — inside the transaction; an empty cart is an `ErrInvalidInput` → `400` ✅ 2026-11-23
  - [x] `ValidateCard` → `400` on failure — checked first, before any transaction ✅ 2026-11-23
  - [x] build `order_items` snapshot from current product name + `price_ht_cents` + `price_ttc_cents` + qty — one `NewOrderItem` per cart line ✅ 2026-11-23
  - [x] `OrderRepo.create(..., initialStatus = "payé", changedBy = user.ID)` with a `CMD-` id (retry on unique) — `Status: StatusPaid`, `ChangedBy: userID`; the `CMD-` id retry is `ON CONFLICT DO NOTHING` (Task 13) ✅ 2026-11-23
  - [x] store the cart's current `BSK-` id as `orders.basket_id` — `NewOrder.BasketID` ✅ 2026-11-23
  - [x] `CartRepo.clear(cartID)` + `CartRepo.rotateBusinessID(cartID)` (fresh `BSK-` id) — `Clear` then `RotateBusinessID`, in the same transaction ✅ 2026-11-23
  - [x] `201 Order` — `toOrderResponse` (items, history, `basket_id`, `cancel_reason: null`) ✅ 2026-11-23
- [x] Card data is validated then discarded — **never stored, never logged** — `PayInput` is only passed to `ValidateCard`; error messages never echo it; a handler test and the live run check that neither the response nor the server log contain the card number ✅ 2026-11-23

## Done when
- curl: pay a non-empty cart → `201` with a `CMD-` order, `status = "payé"`, item snapshot matches, cart now empty ✅ verified live: cart total 21200 → order `CMD-GQJ3H7` in `payé`, `basket_id` = the cart's old `BSK-` id, 2 snapshot lines, 1 history row, cart empty with a new `BSK-` id
- Invalid Luhn / past expiry / bad CVC → `400` with a clear message ✅ (no Luhn by decision) expired card, short number, bad CVC and malformed body all `400`, and the cart stays full
- Paying an empty cart → `400` ✅ `400`

## Notes / gotchas
- Do the whole thing in **one DB transaction** (create order + items + history + clear cart + rotate `BSK-` id) so a failure leaves nothing half-done.
- Snapshot means: if the product price changes tomorrow, this order still shows today's price.
- After payment the cart keeps its row but gets a **new** `BSK-` id; the old one lives on in `orders.basket_id`.
- **Use `domain.Transactor` (Task 13)**: `transactor.WithinTx(ctx, func(ctx) error { orders.Create(ctx, …); carts.Clear(ctx, …); carts.RotateBusinessID(ctx, …) })`. Pass the `ctx` that the function receives to every repository call, and the three writes become one transaction.
- `domain.NewOrder` carries the snapshot (`NewOrderItem`: product id, name, unit HT/TTC, qty), the cart's `BSK-` id as `BasketID`, `Status: StatusPaid` and `ChangedBy: user.ID`.
- Tests: `domain/card_test.go`, `service/order_test.go` (the transaction's `ctx` reaches every repository call: a deliberately wrong closure made this test fail; an invalid card or an empty cart stops before creating anything; a failing order creation leaves the cart untouched), `handler/order_test.go` (201 shape, error statuses, the card number never echoed), and `repository/tx_test.go` (the real rollback).
- Known limitation: two simultaneous payments of the same cart could each create an order; a `SELECT … FOR UPDATE` on the cart row at the start of the transaction would close it (optional hardening).
- `cmd/server/main.go` now groups the use cases in a small `services` struct; `NewRouter` takes four handlers.
