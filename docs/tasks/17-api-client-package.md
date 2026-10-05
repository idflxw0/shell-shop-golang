# Task 17 — API client package

**Priority:** 17 · **Owner:** Both (design together) · **Block:** 4 · **Status:** not started
**Blocked by:** [Task 05](05-register-login-logout.md) (enough endpoints to start; extend as later tasks land)

## Goal
One typed Go client for the HTTP API, used by both TUIs and the SSH programs.

## Depends on
- [Task 05](05-register-login-logout.md) onward (wrap endpoints as they stabilise)

## Scope
- [ ] `internal/apiclient`: `type Client struct { BaseURL string; HTTP *http.Client; token string }`
- [ ] `SetToken(t)`, and store it after `Login`
- [ ] Typed methods mirroring [05-api-contract.md](../05-api-contract.md): `Register`, `Confirm`, `Login`, `Logout`, `ForgotPassword`, `ResetPassword`, `SearchProducts`, `GetProduct`, `AdminCreateProduct`, `GetCart`, `AddCartItem`, `SetCartItemQty`, `RemoveCartItem`, `PayCart`, `ListOrders`, `GetOrder`, `AdminSetOrderStatus`, `AdminCreateOrder`, `AdminListUsers`, `AdminCreateUser`, `AdminUpdateUser`, `AdminDeleteUser`, `AdminConfirmUser`
- [ ] Shared request helper: marshal body, set `Authorization`, decode JSON, map non-2xx to a typed `APIError{Status int; Message string}`
- [ ] Domain DTO structs (can live here or in a shared `internal/domain` types file — pick one, document it)

## Done when
- A throwaway `main` (or a test) does `Login` then `SearchProducts` and prints results
- `APIError` carries the server's `{"error": ...}` message and status
- Both `cmd/client` and `cmd/admin` import only this package to reach the server

## Notes / gotchas
- Keep it dumb: no retries, no caching, no logging — the TUI decides what to do with errors.
- `http.Client` with a sane `Timeout`.
- This package is the seam that lets Dev A and Dev B build TUIs in parallel — freeze the method signatures early even if bodies are stubbed.
