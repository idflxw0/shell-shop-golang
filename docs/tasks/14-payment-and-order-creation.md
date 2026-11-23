# Task 14 — Payment: card validation + order creation

**Priority:** 14 · **Owner:** Dev A · **Block:** 3 · **Status:** not started
**Blocked by:** [Task 12](12-cart-endpoints.md), [Task 13](13-orders-schema-repos-state-machine.md)

## Goal
Pay the caller's cart: validate card details (format only), snapshot the cart into an immutable order, empty the cart.

## Depends on
- [Task 12](12-cart-endpoints.md) (cart), [Task 13](13-orders-schema-repos-state-machine.md) (OrderRepo + state machine)

## Scope
- [x] `internal/domain`: `ValidateCard(number, expMonth, expYear, cvc, now)` — number 13–19 digits (spaces and dashes removed first), month 1–12, 4-digit year, not expired (valid through the end of the expiry month), CVC 3–4 digits. **The Luhn check was dropped on purpose**: the subject only asks to be able to enter the card number, expiry and CVC (no Stripe, no real payment), and a strict checksum could reject a number typed in front of the teacher. Hand-rolled, `now` is a parameter so tests do not depend on the date, error messages never echo the card details ✅ 2026-11-23
- [ ] `POST /cart/pay` `{card_number, exp_month, exp_year, cvc}`:
  - [ ] load cart with items; `400` if empty
  - [ ] `ValidateCard` → `400` on failure
  - [ ] build `order_items` snapshot from current product name + `price_ht_cents` + `price_ttc_cents` + qty
  - [ ] `OrderRepo.create(..., initialStatus = "payé", changedBy = user.ID)` with a `CMD-` id (retry on unique)
  - [ ] store the cart's current `BSK-` id as `orders.basket_id`
  - [ ] `CartRepo.clear(cartID)` + `CartRepo.rotateBusinessID(cartID)` (fresh `BSK-` id)
  - [ ] `201 Order`
- [ ] Card data is validated then discarded — **never stored, never logged**

## Done when
- curl: pay a non-empty cart → `201` with a `CMD-` order, `status = "payé"`, item snapshot matches, cart now empty
- Invalid Luhn / past expiry / bad CVC → `400` with a clear message
- Paying an empty cart → `400`

## Notes / gotchas
- Do the whole thing in **one DB transaction** (create order + items + history + clear cart + rotate `BSK-` id) so a failure leaves nothing half-done.
- Snapshot means: if the product price changes tomorrow, this order still shows today's price.
- After payment the cart keeps its row but gets a **new** `BSK-` id; the old one lives on in `orders.basket_id`.
- **Use `domain.Transactor` (Task 13)**: `transactor.WithinTx(ctx, func(ctx) error { orders.Create(ctx, …); carts.Clear(ctx, …); carts.RotateBusinessID(ctx, …) })`. Pass the `ctx` that the function receives to every repository call, and the three writes become one transaction.
- `domain.NewOrder` carries the snapshot (`NewOrderItem`: product id, name, unit HT/TTC, qty), the cart's `BSK-` id as `BasketID`, `Status: StatusPaid` and `ChangedBy: user.ID`.
