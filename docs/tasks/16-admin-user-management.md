# Task 16 — Admin user management

**Priority:** 16 · **Owner:** Dev A · **Block:** 4 · **Status:** done
**Blocked by:** [Task 08](08-role-middleware-and-seed.md)

## Goal
Admin CRUD over users, including confirm.

## Depends on
- [Task 08](08-role-middleware-and-seed.md) (requireAdmin), [Task 04](04-auth-schema-hashing-sessions.md) (UserRepo)

## Scope
- [x] `GET /admin/users` `?q=` → list (optional email substring filter); never return hash/salt — `UserAdminHandler.List`; filter on email, username and names (case-insensitive, `%`/`_` literal), capped at 200; the DTO has no hash or salt ✅ 2026-11-23
- [x] `POST /admin/users` `{email, password, role, confirmed?}` → create (hash password); `role` in `{client,admin}` — role `client` by default, `admin` allowed, optional `confirmed`; same validation as registration; no mail is sent; `409` for a taken email or username ✅ 2026-11-23
- [x] `PATCH /admin/users/{id}` `{email?, role?, confirmed?, password?}` → partial update — partial update through `UserUpdate` (nil = unchanged, one `UPDATE` built from the given fields, password hashed); `400` when nothing is given, an empty name, a bad role or a short password ✅ 2026-11-23
- [x] `DELETE /admin/users/{id}` → `204`; cascade removes their sessions/cart/verification codes (FKs already `ON DELETE CASCADE`); block deleting yourself — `204`; cascade removes sessions, cart and codes; guards: not yourself, not the last administrator; a user with orders or order history gives `409` ✅ 2026-11-23
- [x] `POST /admin/users/{id}/confirm` → set `confirmed=true` — `200 User` ✅ 2026-11-23

## Done when
- curl (as admin): create → list → patch role → confirm → delete, all work ✅ verified live (29 checks)
- Client token on any of these → `403` ✅ (all five routes, also `401` without a token)
- Deleting the last admin, or yourself → `400` (guard) ✅ yourself; the last-admin guard is covered by service tests, since in practice the caller is an admin, and demoting yourself is blocked too

## Notes / gotchas
- `UserRepo` needs a few new methods (`list`, `update`, `delete`) — extend, don't fork.
- Changing a user's email must keep the `UNIQUE` constraint honest → surface a `409` on conflict.
- Orders reference `users(id)` **without** cascade — decide: block deleting a user who has orders, or `ON DELETE SET NULL`/restrict. Simplest: block with `409` if they have orders.
- A user who has orders cannot be deleted (`orders.user_id` has no cascade, by design). The delete endpoint must return `409` with a clear message instead of a `500`; deleting a user without orders also removes their cart, sessions and codes (those cascade).
- `UserRepository` gained `List`, `Update(id, UserUpdate)`, `Delete`, `CountAdmins` (in `repository/userAdmin.go`); service `UserAdminService` (`user_admin.go`); `dto_user.go`; `NewRouter` takes a fifth handler.
