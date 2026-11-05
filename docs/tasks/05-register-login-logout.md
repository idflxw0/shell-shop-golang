# Task 05 — Register / login / logout endpoints

**Priority:** 05 · **Owner:** Dev A · **Block:** 1 · **Status:** not started
**Blocked by:** [Task 04](04-auth-schema-hashing-sessions.md)

## Goal
The core auth HTTP endpoints and the Bearer-auth middleware.

## Depends on
- [Task 04](04-auth-schema-hashing-sessions.md)

## Scope
- [ ] `POST /auth/register` `{email, password}` → validate email format + password length; create user `role=client`, `confirmed=false`; create a `confirm` verification code; hand it to the mailer ([Task 07](07-confirmation-and-reset-flows.md)) — until then, `log.Printf` it; `201 {user_id}`
- [ ] `POST /auth/login` `{email, password}` → verify; `403` if `!confirmed`; create session; `200 {token, role}`
- [ ] `POST /auth/logout` (Bearer) → delete session; `204`
- [ ] `internal/handler`: `authMiddleware` — reads `Authorization: Bearer`, hashes, loads session (reject expired), loads user, puts user in `r.Context()`
- [ ] JSON helpers: `readJSON`, `writeJSON`, `writeErr`

## Done when
- curl: register → (grab code from log) → login → call an authed route → logout; logout twice → `401`
- Login before confirm → `403`
- Bad password → `401`, no user enumeration difference between "no user" and "bad password"

## Notes / gotchas
- Constant-time-ish: always run `VerifyPassword` even when the user doesn't exist (compare against a dummy hash) to avoid timing/enumeration leaks — optional but a good defense point.
- Email validation: a simple `net/mail.ParseAddress` is enough; don't pull a validator lib.
- Keep handlers thin — decode the dto, call the service, map the result/error to JSON + status code. No SQL and no business rules in handlers.
