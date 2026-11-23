# Task 15 — Order endpoints: client view + admin management

**Priority:** 15 · **Owner:** Dev A · **Block:** 3 · **Status:** not started
**Blocked by:** [Task 13](13-orders-schema-repos-state-machine.md), [Task 14](14-payment-and-order-creation.md), [Task 08](08-role-middleware-and-seed.md)

## Goal
Clients read their own orders; admins change status and create orders on behalf of any user.

## Depends on
- [Task 13](13-orders-schema-repos-state-machine.md), [Task 14](14-payment-and-order-creation.md), [Task 08](08-role-middleware-and-seed.md)

## Scope
- [ ] `GET /orders` (user) → caller's own orders, newest first (summary: business_id, status, total, created_at)
- [ ] `GET /orders/{business_id}` (user) → full order incl. items + history; `404` if not caller's (admin may read any)
- [ ] `PATCH /admin/orders/{business_id}/status` (admin) `{status, reason?}` → `ValidateStatusChange` → `OrderRepo.updateStatus`; `400` on bad transition or missing reason for `annulé`
- [ ] `POST /admin/orders` (admin) `{user_id, items: [{product_id, qty}], status?}` → build order directly (snapshot from current products), no cart involved; default status `en attente`, reject terminal status as initial

## Done when
- Client sees only their orders; cannot mutate any
- Admin walks an order `payé → en cours de livraison → livré`
- Admin cancels an order with a reason; without a reason → `400`
- Admin creates an order for another user; it appears in that user's `GET /orders`

## Notes / gotchas
- Reuse the snapshot builder from [Task 14](14-payment-and-order-creation.md) for `POST /admin/orders`.
- `changed_by` on every history row = the acting admin's user id.
- Don't expose an edit-items or delete-order endpoint — orders are immutable except status.
- Service layout (decided 2026-11-23): two services in `internal/service`, split by audience. `OrderService` (`order.go`) is the customer side: `Pay`, `ListMine`, `GetMine(userID, id)` (someone else's order is `ErrNotFound`, never "forbidden"). `OrderAdminService` (`order_admin.go`) is the admin side: `Get(id)`, `ChangeStatus`, `CreateForUser` (dependencies: orders, users, products). No role `if` inside the services: the `/admin/...` routes are behind `RequireAdmin`.
