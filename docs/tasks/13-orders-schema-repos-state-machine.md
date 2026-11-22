# Task 13 — Orders: schema, repos, status state machine

**Priority:** 13 · **Owner:** Dev B (schema/repos) + Dev A (state machine) · **Block:** 3 · **Status:** done
**Blocked by:** [Task 10](10-catalog-cart-schema-repos.md)

## Goal
The order data layer and the transition rules.

## Depends on
- [Task 10](10-catalog-cart-schema-repos.md)

## Scope
- [x] `migrations/0003_orders.sql` — `orders`, `order_items`, `order_status_history` per [06-database-schema.md](../06-database-schema.md) — now `internal/repository/migrations/0003_orders.sql`. `orders.user_id` has **no** `ON DELETE CASCADE` on purpose: a user who has orders cannot be deleted (Task 16 must turn that into a clean `409`) ✅ 2026-11-22
- [x] `internal/repository`: `OrderRepo` — `create(order, items, basketID, initialStatus, changedBy)` (writes order + items + a history row with `from_status = NULL`), `byBusinessID`, `listForUser(userID)`, `updateStatus(orderID, from, to, reason, changedBy)` (order row + history row, in one tx) — `Create` (validates, then order + lines + first history row in one transaction; the `CMD-` id is drawn with `ON CONFLICT (business_id) DO NOTHING` and retried, so a collision does not abort a caller's transaction), `FindByBusinessID` (with lines and history), `ListForUser` (newest first, summary), `UpdateStatus` (validates with `ValidateStatusChange`, then `UPDATE … WHERE id = $1 AND status = $from` + history row; `ErrNotFound` for a missing order, `ErrConflict` if the status moved on; returns the updated order) ✅ 2026-11-22
- [x] `internal/domain`: `type Status string` + `var allowedTransitions map[Status][]Status` + `CanTransition(from, to) bool` + `IsTerminal(s) bool` (see [04-domain-model.md](../04-domain-model.md)) — `Status` constants with the French labels, `Statuses()`, `Valid()`, `IsTerminal()`, `CanTransition`, `AllowedTransitions`; entities `Order`, `OrderItem`, `StatusChange`, `NewOrder` (+`Validate`, `TotalTTC`), `OrderRepository` interface ✅ 2026-11-22
- [x] `internal/domain`: `ValidateStatusChange(from, to, reason)` → error (`annulé` requires non-empty reason; transition must be allowed) — `ErrInvalidTransition` (message lists the allowed statuses) and `ErrInvalidInput` for a missing cancel reason; new `ErrConflict`; both mapped in `writeServiceError` (400 and 409) ✅ 2026-11-22

## Done when
- `0003` applies on main + test DB ✅ (dev DB by `make seed`, test DB by every repository test)
- `go test ./internal/domain/...` covers every allowed transition + a rejected one + the "annulé needs reason" rule ✅ `order_test.go` checks all 25 (from, to) pairs against the table of allowed transitions
- Integration test: create an order, `updateStatus` twice, history has 3 rows ✅ `TestOrderRepo_UpdateStatusRecordsTheHistory`

## Notes / gotchas
- The state machine lives in `domain`, **not** in SQL — the DB `CHECK` only constrains the value set, not the transitions.
- `updateStatus` must be a no-op-safe tx: re-check `from` inside the tx (`WHERE status = $from`) to avoid races.
- Store the exact French status strings from [04-domain-model.md](../04-domain-model.md) — they're user-facing.

## Added beyond the original scope: transactions
Task 14 needs the order, its lines, the cart clean-up and the new `BSK-` id to succeed or fail together, across three repositories. So, in this task:
- `domain.Transactor` (`WithinTx(ctx, fn)`) and `repository.Transactor` begin a transaction, put it in the context, and commit or roll back. Nested calls join the outer transaction.
- `repository.DBTX` (the methods shared by `*sql.DB` and `*sql.Tx`) and `conn(ctx, db)` let a repository use the transaction found in its context. `ProductRepo`, `CartRepo` and `OrderRepo` do; `UserRepo`, `SessionRepo` and `VerificationCodeRepo` do not need to.
- `tx_test.go` proves it: an order created, a cart cleared and its id rotated inside a failing transaction leave nothing behind.
