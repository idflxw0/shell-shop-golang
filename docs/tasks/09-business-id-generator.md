# Task 09 — Business-id generator

**Priority:** 09 · **Owner:** Dev B · **Block:** 2 · **Status:** done
**Blocked by:** [Task 03](03-app-bootstrap.md)

## Goal
`PDT-…` / `BSK-…` / `CMD-…` id generation, unique and readable.

## Depends on
- [Task 03](03-app-bootstrap.md)

## Scope
- [x] `internal/id`: `New(prefix string) string` → `prefix + "-" + 6` Crockford base32 chars (`0-9A-Z` minus `I L O U`), source `crypto/rand` — `internal/id/id.go`; `rand.Read` never fails since Go 1.24, and `byte & 31` over a 32-symbol alphabet is exactly uniform ✅ 2026-11-22
- [x] Named helpers: `NewProduct()`, `NewCart()`, `NewOrder()` ✅ 2026-11-22
- [x] Caller pattern documented: insert, on unique-violation retry (bounded, e.g. 5 attempts) — in the package comment of `internal/id/doc.go` ✅ 2026-11-22
- [x] Tests: format regex `^(PDT|BSK|CMD)-[0-9A-HJKMNP-TV-Z]{6}$`, correct prefix, no forbidden letters, ~100k draws with no collision and roughly uniform — `internal/id/id_test.go`. **The task's "~100k draws with no collision" cannot hold**: by the birthday paradox, 100,000 draws over 2^30 values give about 4.7 expected repeats, so that test would fail most runs. The test instead requires fewer than 26 repeats and checks that every symbol appears about equally often (±5%). This is also why callers must retry on a unique-constraint violation ✅ 2026-11-22

## Done when
- `go test ./internal/id/...` green ✅ (also stable over 30 consecutive runs)

## Notes / gotchas
- 6 Crockford chars = 30 bits (~1 billion values) — matches the subject's examples, which all have 6 chars after the prefix — plenty here; the DB unique index is the real guarantee, the generator just needs a retry hook.
- Keep it dependency-free — `crypto/rand` + a 32-rune alphabet, modulo-reduce carefully (reject-sample or use enough bytes to keep bias negligible).
