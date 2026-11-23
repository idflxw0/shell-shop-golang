# Task 15 — Order endpoints: client view + admin management

**Priority:** 15 · **Owner:** Dev A · **Block:** 3 · **Status:** done
**Blocked by:** [Task 13](13-orders-schema-repos-state-machine.md), [Task 14](14-payment-and-order-creation.md), [Task 08](08-role-middleware-and-seed.md)

## Goal
Clients read their own orders; admins change status and create orders on behalf of any user.

## Depends on
- [Task 13](13-orders-schema-repos-state-machine.md), [Task 14](14-payment-and-order-creation.md), [Task 08](08-role-middleware-and-seed.md)

## Scope
- [x] `GET /orders` (user) → caller's own orders, newest first (summary: business_id, status, total, created_at) — `OrderHandler.List`, summaries only (`business_id`, `status`, `total_ttc_cents`, `created_at`), `{"orders": []}` when empty ✅ 2026-11-23
- [x] `GET /orders/{business_id}` (user) → full order incl. items + history; `404` if not caller's (admin may read any) — `OrderHandler.Get` picks `OrderService.GetMine` for a client (someone else's order is `404`) and `OrderAdminService.Get` for an admin ✅ 2026-11-23
- [x] `PATCH /admin/orders/{business_id}/status` (admin) `{status, reason?}` → `ValidateStatusChange` → `OrderRepo.updateStatus`; `400` on bad transition or missing reason for `annulé` — `OrderHandler.ChangeStatus`; `400` for a forbidden transition, unknown status or a missing cancel reason, `404` unknown order, `409` if another admin changed it first ✅ 2026-11-23
- [x] `POST /admin/orders` (admin) `{user_id, items: [{product_id, qty}], status?}` → build order directly (snapshot from current products), no cart involved; default status `en attente`, reject terminal status as initial — `OrderHandler.CreateOrder`; `201 Order` with `basket_id: null`, status `en attente` by default; `404` unknown user or product, `400` for a bad quantity, no items or a final status ✅ 2026-11-23

## Done when
- Client sees only their orders; cannot mutate any ✅ verified live (a second client gets `404` on the first one's order, and `403` on the admin routes)
- Admin walks an order `payé → en cours de livraison → livré` ✅ verified live (3 history rows; a final status refuses any further change)
- Admin cancels an order with a reason; without a reason → `400` ✅ verified live
- Admin creates an order for another user; it appears in that user's `GET /orders` ✅ verified live

## Notes / gotchas
- Reuse the snapshot builder from [Task 14](14-payment-and-order-creation.md) for `POST /admin/orders`.
- `changed_by` on every history row = the acting admin's user id.
- Don't expose an edit-items or delete-order endpoint — orders are immutable except status.
- Service layout (decided 2026-11-23): two services in `internal/service`, split by audience. `OrderService` (`order.go`) is the customer side: `Pay`, `ListMine`, `GetMine(userID, id)` (someone else's order is `ErrNotFound`, never "forbidden"). `OrderAdminService` (`order_admin.go`) is the admin side: `Get(id)`, `ChangeStatus`, `CreateForUser` (dependencies: orders, users, products). No role `if` inside the services: the `/admin/...` routes are behind `RequireAdmin`.
- Tests: `handler/order_routes_test.go` (auth, role per route, error mapping, input mapping), `service/order_admin_test.go`, `service/order_test.go`.
