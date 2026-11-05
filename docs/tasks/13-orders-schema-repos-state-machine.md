# Task 13 — Orders: schema, repos, status state machine

**Priority:** 13 · **Owner:** Dev B (schema/repos) + Dev A (state machine) · **Block:** 3 · **Status:** not started
**Blocked by:** [Task 10](10-catalog-cart-schema-repos.md)

## Goal
The order data layer and the transition rules.

## Depends on
- [Task 10](10-catalog-cart-schema-repos.md)

## Scope
- [ ] `migrations/0003_orders.sql` — `orders`, `order_items`, `order_status_history` per [06-database-schema.md](../06-database-schema.md)
- [ ] `internal/repository`: `OrderRepo` — `create(order, items, basketID, initialStatus, changedBy)` (writes order + items + a history row with `from_status = NULL`), `byBusinessID`, `listForUser(userID)`, `updateStatus(orderID, from, to, reason, changedBy)` (order row + history row, in one tx)
- [ ] `internal/domain`: `type Status string` + `var allowedTransitions map[Status][]Status` + `CanTransition(from, to) bool` + `IsTerminal(s) bool` (see [04-domain-model.md](../04-domain-model.md))
- [ ] `internal/domain`: `ValidateStatusChange(from, to, reason)` → error (`annulé` requires non-empty reason; transition must be allowed)

## Done when
- `0003` applies on main + test DB
- `go test ./internal/domain/...` covers every allowed transition + a rejected one + the "annulé needs reason" rule
- Integration test: create an order, `updateStatus` twice, history has 3 rows

## Notes / gotchas
- The state machine lives in `domain`, **not** in SQL — the DB `CHECK` only constrains the value set, not the transitions.
- `updateStatus` must be a no-op-safe tx: re-check `from` inside the tx (`WHERE status = $from`) to avoid races.
- Store the exact French status strings from [04-domain-model.md](../04-domain-model.md) — they're user-facing.
