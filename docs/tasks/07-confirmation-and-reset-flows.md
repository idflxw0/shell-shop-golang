# Task 07 — Email confirmation + password reset flows

**Priority:** 07 · **Owner:** Dev A · **Block:** 1 · **Status:** done
**Blocked by:** [Task 05](05-register-login-logout.md), [Task 06](06-mailer-abstraction.md)

## Goal
Complete the account lifecycle: confirm a new account, reset a forgotten password — both via a mailed 6-digit code.

## Depends on
- [Task 05](05-register-login-logout.md) (endpoints + middleware)
- [Task 06](06-mailer-abstraction.md) (mailer)

## Scope
- [x] Code helper: random 6-digit, `sha256` stored, `const codeTTL = 15m`, single-use — `auth.NewVerificationCode`/`HashCode`/`CodeMatches` (constant-time), `verificationCodeTTL` = 15 min; `AuthService.issueCode` (create, store hash, log, mail) and `consumeCode` (latest code, unused, not expired, constant-time match, then `MarkUsed`) in `internal/service/account.go` ✅ 2026-11-22
- [x] `POST /auth/confirm` `{email, code}` → validate latest unused non-expired `confirm` code → set `confirmed=true`, mark code used — `ConfirmEmail`; every failure (unknown email, no code, wrong, expired, used) is the same `ErrInvalidCode` → `400` ✅ 2026-11-22
- [x] `POST /auth/confirm/resend` `{email}` → new code + email; throttle (e.g. max 1 / 60s / user); always `202` — `ResendConfirmation`; silently does nothing for an unknown or already-confirmed account and within 60 s of the last code (creation time is derived from `expires_at - TTL`, since `verification_codes` has no `created_at`) ✅ 2026-11-22
- [x] `POST /auth/password/forgot` `{email}` → if user exists, create `reset` code + email; **always `200`** (no enumeration) — `ForgotPassword`, same throttle; always `200` ✅ 2026-11-22
- [x] `POST /auth/password/reset` `{email, code, new_password}` → validate code → `updatePassword` → `SessionRepo.deleteAllForUser` — `ResetPassword`; the new password is validated **before** the code is consumed, so a weak password does not burn the code; then `UpdatePassword` + `DeleteAllForUser` ✅ 2026-11-22
- [x] Wire `register` ([Task 05](05-register-login-logout.md)) to actually send the confirm code through the mailer — `Register` now calls the shared `issueCode` ✅ 2026-11-22

## Done when
- curl: register → confirm with the mailed code → login succeeds ✅ verified live
- curl: forgot → reset with code → old sessions rejected → login with new password ✅ verified live
- Expired / reused / wrong code → `400` ✅ (service tests cover expired; live run covers wrong and reused)
- All codes visible in Mailpit ✅ (host UI: `http://localhost:8026`)

## Notes / gotchas
- One active code per (user, purpose): creating a new one should invalidate prior unused ones (or just always pick the latest and check `used_at`/`expires_at`).
- Don't leak whether an email exists in `forgot` — same response, same timing where practical.
- 6-digit numeric is fine; keep it simple for the demo.
- Known limitation: there is no cap on wrong-code attempts, so a 6-digit code could in theory be brute-forced during its 15 minutes; the single-use rule, the short expiry and the `ErrInvalidCode` uniformity are the current protections. A per-user attempt counter would be the next step if time allows (mention it at the defence).
- The `forgot` endpoint hides whether an email exists by its response; the response time still differs slightly (a known account sends a mail), as the task notes allow.
