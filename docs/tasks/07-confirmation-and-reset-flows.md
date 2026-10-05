# Task 07 — Email confirmation + password reset flows

**Priority:** 07 · **Owner:** Dev A · **Block:** 1 · **Status:** not started
**Blocked by:** [Task 05](05-register-login-logout.md), [Task 06](06-mailer-abstraction.md)

## Goal
Complete the account lifecycle: confirm a new account, reset a forgotten password — both via a mailed 6-digit code.

## Depends on
- [Task 05](05-register-login-logout.md) (endpoints + middleware)
- [Task 06](06-mailer-abstraction.md) (mailer)

## Scope
- [ ] Code helper: random 6-digit, `sha256` stored, `const codeTTL = 15m`, single-use
- [ ] `POST /auth/confirm` `{email, code}` → validate latest unused non-expired `confirm` code → set `confirmed=true`, mark code used
- [ ] `POST /auth/confirm/resend` `{email}` → new code + email; throttle (e.g. max 1 / 60s / user); always `202`
- [ ] `POST /auth/password/forgot` `{email}` → if user exists, create `reset` code + email; **always `200`** (no enumeration)
- [ ] `POST /auth/password/reset` `{email, code, new_password}` → validate code → `updatePassword` → `SessionRepo.deleteAllForUser`
- [ ] Wire `register` ([Task 05](05-register-login-logout.md)) to actually send the confirm code through the mailer

## Done when
- curl: register → confirm with the mailed code → login succeeds
- curl: forgot → reset with code → old sessions rejected → login with new password
- Expired / reused / wrong code → `400`
- All codes visible in Mailpit

## Notes / gotchas
- One active code per (user, purpose): creating a new one should invalidate prior unused ones (or just always pick the latest and check `used_at`/`expires_at`).
- Don't leak whether an email exists in `forgot` — same response, same timing where practical.
- 6-digit numeric is fine; keep it simple for the demo.
