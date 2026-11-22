# Task 04 — Auth: schema, password hashing, sessions

**Priority:** 04 · **Owner:** Dev B (schema/repos) + Dev A (crypto) · **Block:** 1 · **Status:** done
**Blocked by:** [Task 03](03-app-bootstrap.md)

## Goal
The auth data layer: tables, pbkdf2 hashing, opaque session tokens.

## Depends on
- [Task 03](03-app-bootstrap.md)

## Scope
- [x] `internal/repository/migrations/0001_auth.sql` — `users`, `sessions`, `verification_codes` per [06-database-schema.md](../06-database-schema.md) ✅ 2026-11-05. `users` also has `username`, `first_name`, `last_name` and `updated_at` (decided 2026-11-05; not in the original schema doc, which still needs syncing)
- [x] `internal/domain`: `User` (no hash/salt), `Session`, `VerificationCode` structs ✅ 2026-11-05
- [x] `internal/domain`: removed the `json` tags from `User` (they move to `handler/dto` in [Task 05](05-register-login-logout.md)); sentinel errors (`ErrNotFound`, `ErrInvalidCredentials`, `ErrEmailTaken`, `ErrUsernameTaken`); `UserRepository` interface with `NewUser` and `UserCredentials` ✅ 2026-11-18
- [x] `internal/domain`: `SessionRepository` — `Create(ctx, tokenHash, userID, expiresAt)`, `FindByTokenHash` (no expiry check: the service does it), `Delete` and `DeleteAllForUser` (idempotent, no `ErrNotFound`) ✅ 2026-11-18
- [x] `internal/domain`: `VerificationCodeRepository` — `Create(ctx, userID, purpose, codeHash, expiresAt)`, `FindLatest(ctx, userID, purpose)` (newest code as stored; the service checks `UsedAt` and `ExpiresAt`; `ErrNotFound` if none), `MarkUsed(ctx, id)` (`ErrNotFound` if the code is missing or already used, which also blocks double use). Replaces the earlier `latestValid` name ✅ 2026-11-22
- [x] `internal/repository`: `UserRepo` (create with duplicate-email/username detection via `SQLState() == "23505"` without importing pgx, `FindByID`, `FindByEmail`, `FindCredentialsByEmail`, `SetConfirmed`, `UpdatePassword`) with integration tests against the test DB (`newTestDB` helper runs the embedded migrations and truncates) ✅ 2026-11-18
- [x] `internal/repository`: `SessionRepo` (create, `FindByTokenHash`, delete, `DeleteAllForUser`) with integration tests ✅ 2026-11-18
- [x] `internal/repository`: `VerificationCodeRepo` (create, `FindLatest` with `ORDER BY created_at DESC LIMIT 1`, `MarkUsed` with `WHERE id = $1 AND used_at IS NULL`) with integration tests ✅ 2026-11-22
- [x] `internal/auth`: `HashPassword(pw) -> (hash, salt []byte)` and `VerifyPassword(pw, hash, salt) -> bool` using `crypto/pbkdf2` + `crypto/sha256`, `const pbkdf2Iters` (e.g. 210_000), 16-byte salt from `crypto/rand` ✅ 2026-11-22. Implemented with `crypto/pbkdf2`, `crypto/subtle.ConstantTimeCompare`; `HashPassword` returns `(hash, salt []byte, err error)` because `rand.Read`/`pbkdf2.Key` can fail
- [x] `internal/auth`: `NewSessionToken() -> (token string, hash []byte)` — 32 bytes `crypto/rand`, base64url; `hash = sha256(token)`; `const sessionTTL` (e.g. 720h) ✅ 2026-11-22. Returns `(token, hash, err)`; exported `SessionTTL` (30 days) so the service can compute `expiresAt`; extra `HashToken(token) []byte` so the auth middleware hashes a presented token the same way

## Done when
- `go test ./internal/auth/...` — hash/verify round-trip passes, wrong password fails, salts differ per call ✅
- Migration applies cleanly on both main and test DB (the test DB is verified: every repository test runs `MigrateEmbedded` on it)
- An integration test can create a user + session and fetch them back by hash ✅ (`TestSessionRepo_CreateFindDelete`)

## Notes / gotchas
- Store **hash and salt as BYTEA**, not hex strings.
- Never return `password_hash`/`password_salt` from any repo method used by the API layer — keep them on an internal struct.
- `sessions.token_hash` is the PK; look up by hash, never store the raw token.
