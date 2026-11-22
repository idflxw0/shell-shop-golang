# Task 16 — Admin user management

**Priority:** 16 · **Owner:** Dev A · **Block:** 4 · **Status:** not started
**Blocked by:** [Task 08](08-role-middleware-and-seed.md)

## Goal
Admin CRUD over users, including confirm.

## Depends on
- [Task 08](08-role-middleware-and-seed.md) (requireAdmin), [Task 04](04-auth-schema-hashing-sessions.md) (UserRepo)

## Scope
- [ ] `GET /admin/users` `?q=` → list (optional email substring filter); never return hash/salt
- [ ] `POST /admin/users` `{email, password, role, confirmed?}` → create (hash password); `role` in `{client,admin}`
- [ ] `PATCH /admin/users/{id}` `{email?, role?, confirmed?, password?}` → partial update
- [ ] `DELETE /admin/users/{id}` → `204`; cascade removes their sessions/cart/verification codes (FKs already `ON DELETE CASCADE`); block deleting yourself
- [ ] `POST /admin/users/{id}/confirm` → set `confirmed=true`

## Done when
- curl (as admin): create → list → patch role → confirm → delete, all work
- Client token on any of these → `403`
- Deleting the last admin, or yourself → `400` (guard)

## Notes / gotchas
- `UserRepo` needs a few new methods (`list`, `update`, `delete`) — extend, don't fork.
- Changing a user's email must keep the `UNIQUE` constraint honest → surface a `409` on conflict.
- Orders reference `users(id)` **without** cascade — decide: block deleting a user who has orders, or `ON DELETE SET NULL`/restrict. Simplest: block with `409` if they have orders.
- A user who has orders cannot be deleted (`orders.user_id` has no cascade, by design). The delete endpoint must return `409` with a clear message instead of a `500`; deleting a user without orders also removes their cart, sessions and codes (those cascade).
