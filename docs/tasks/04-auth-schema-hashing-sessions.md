# Task 04 — Auth: schema, password hashing, sessions

**Priority:** 04 · **Owner:** Dev B (schema/repos) + Dev A (crypto) · **Block:** 1 · **Status:** in progress (migration + domain models done; repos and `internal/auth` to do)
**Blocked by:** [Task 03](03-app-bootstrap.md)

## Goal
The auth data layer: tables, pbkdf2 hashing, opaque session tokens.

## Depends on
- [Task 03](03-app-bootstrap.md)

## Scope
- [x] `internal/repository/migrations/0001_auth.sql` — `users`, `sessions`, `verification_codes` per [06-database-schema.md](../06-database-schema.md) ✅ 2026-11-05. `users` also has `username`, `first_name`, `last_name` and `updated_at` (decided 2026-11-05; not in the original schema doc, which still needs syncing)
- [x] `internal/domain`: `User` (no hash/salt), `Session`, `VerificationCode` structs ✅ 2026-11-05
- [ ] `internal/domain`: remove the `json` tags from `User` (they move to `handler/dto` in [Task 05](05-register-login-logout.md)); add sentinel errors (`ErrNotFound`, `ErrEmailTaken`, `ErrUsernameTaken`) and the `UserRepository`, `SessionRepository`, `VerificationCodeRepository` interfaces (see [03-architecture.md](../03-architecture.md) layers)
- [ ] `internal/repository`: implementations of those interfaces — `UserRepo` (create, byEmail, byID, setConfirmed, updatePassword), `SessionRepo` (create, byTokenHash, delete, deleteAllForUser), `VerificationCodeRepo` (create, latestValid, markUsed)
- [ ] `internal/auth`: `HashPassword(pw) -> (hash, salt []byte)` and `VerifyPassword(pw, hash, salt) -> bool` using `crypto/pbkdf2` + `crypto/sha256`, `const pbkdf2Iters` (e.g. 210_000), 16-byte salt from `crypto/rand`
- [ ] `internal/auth`: `NewSessionToken() -> (token string, hash []byte)` — 32 bytes `crypto/rand`, base64url; `hash = sha256(token)`; `const sessionTTL` (e.g. 720h)

## Done when
- `go test ./internal/auth/...` — hash/verify round-trip passes, wrong password fails, salts differ per call
- Migration applies cleanly on both main and test DB
- An integration test can create a user + session and fetch them back by hash

## Notes / gotchas
- Store **hash and salt as BYTEA**, not hex strings.
- Never return `password_hash`/`password_salt` from any repo method used by the API layer — keep them on an internal struct.
- `sessions.token_hash` is the PK; look up by hash, never store the raw token.
