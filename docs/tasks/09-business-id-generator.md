# Task 09 — Business-id generator

**Priority:** 09 · **Owner:** Dev B · **Block:** 2 · **Status:** not started
**Blocked by:** [Task 03](03-app-bootstrap.md)

## Goal
`PDT-…` / `BSK-…` / `CMD-…` id generation, unique and readable.

## Depends on
- [Task 03](03-app-bootstrap.md)

## Scope
- [ ] `internal/id`: `New(prefix string) string` → `prefix + "-" + 6` Crockford base32 chars (`0-9A-Z` minus `I L O U`), source `crypto/rand`
- [ ] Named helpers: `NewProduct()`, `NewCart()`, `NewOrder()`
- [ ] Caller pattern documented: insert, on unique-violation retry (bounded, e.g. 5 attempts)
- [ ] Tests: format regex `^(PDT|BSK|CMD)-[0-9A-HJKMNP-TV-Z]{6}$`, correct prefix, no forbidden letters, ~100k draws with no collision and roughly uniform

## Done when
- `go test ./internal/id/...` green

## Notes / gotchas
- 6 Crockford chars = 30 bits (~1 billion values) — matches the subject's examples, which all have 6 chars after the prefix — plenty here; the DB unique index is the real guarantee, the generator just needs a retry hook.
- Keep it dependency-free — `crypto/rand` + a 32-rune alphabet, modulo-reduce carefully (reject-sample or use enough bytes to keep bias negligible).
