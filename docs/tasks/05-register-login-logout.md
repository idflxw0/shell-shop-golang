# Task 05 — Register / login / logout endpoints

**Priority:** 05 · **Owner:** Dev A · **Block:** 1 · **Status:** in progress (service layer done; handlers, DTOs, JSON helpers and middleware to do)
**Blocked by:** [Task 04](04-auth-schema-hashing-sessions.md)

## Goal
The core auth HTTP endpoints and the Bearer-auth middleware.

## Depends on
- [Task 04](04-auth-schema-hashing-sessions.md)

## Scope
- [x] `internal/service`: `AuthService` (depends on `domain.UserRepository`, `SessionRepository`, `VerificationCodeRepository` — never on `internal/repository`) with `Register`, `Login`, `Logout`; lower-cases the email, validates, hashes with `auth.HashPassword`, maps repository errors (`ErrEmailTaken`, `ErrUsernameTaken`, `ErrNotFound`, `ErrInvalidCredentials`) ✅ 2026-11-22. `Register` (validate → hash → create client user → create `confirm` code valid 24h → `log.Printf` the code), `Login` (same `ErrInvalidCredentials` for unknown email and wrong password, dummy `VerifyPassword` for timing, password checked before `Confirmed`, only the token hash stored), `Logout` (idempotent) and `Authenticate(token)` (rejects unknown/expired sessions with `ErrUnauthorized`, deleting expired ones). Tested with in-memory fakes. New domain errors: `ErrInvalidInput`, `ErrNotConfirmed`, `ErrUnauthorized`; constants `RoleClient/RoleAdmin`, `PurposeConfirm/PurposeReset`
- [x] `internal/auth`: a 6-digit random code generator returning `(code string, hash []byte)` for the `confirm`/`reset` codes ✅ 2026-11-22 (`NewVerificationCode`, `HashCode`)
- [ ] `POST /auth/register` `{email, password, username, first_name, last_name}` → validate email format, password length and non-empty names; create user `role=client`, `confirmed=false`; create a `confirm` verification code; hand it to the mailer ([Task 07](07-confirmation-and-reset-flows.md)) — until then, `log.Printf` it; `201 {user_id}`; `409` for a taken email or username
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
