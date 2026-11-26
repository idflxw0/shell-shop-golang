# Task 17 — API client package

**Priority:** 17 · **Owner:** Both (design together) · **Block:** 4 · **Status:** done
**Blocked by:** [Task 05](05-register-login-logout.md) (enough endpoints to start; extend as later tasks land)

## Goal
One typed Go client for the HTTP API, used by both TUIs and the SSH programs.

## Depends on
- [Task 05](05-register-login-logout.md) onward (wrap endpoints as they stabilise)

## Scope
- [x] `internal/apiclient`: `type Client struct { BaseURL string; HTTP *http.Client; token string }` — `client.go`: private fields, a 10 s timeout, `New` ✅ 2026-11-26
- [x] `SetToken(t)`, and store it after `Login` — `Login` keeps the token itself, and `Logout` forgets it even if the server refuses ✅ 2026-11-26
- [x] Typed methods mirroring [05-api-contract.md](../05-api-contract.md): `Register`, `Confirm`, `Login`, `Logout`, `ForgotPassword`, `ResetPassword`, `SearchProducts`, `GetProduct`, `AdminCreateProduct`, `GetCart`, `AddCartItem`, `SetCartItemQty`, `RemoveCartItem`, `PayCart`, `ListOrders`, `GetOrder`, `AdminSetOrderStatus`, `AdminCreateOrder`, `AdminListUsers`, `AdminCreateUser`, `AdminUpdateUser`, `AdminDeleteUser`, `AdminConfirmUser` — auth (`auth.go`): `Register`, `Login`, `Logout`, `Confirm`, `ResendConfirmation`, `ForgotPassword`, `ResetPassword`; catalog (`products.go`): `SearchProducts`, `GetProduct`; cart (`cart.go`): `GetCart`, `AddCartItem`, `SetCartItemQty`, `RemoveCartItem`; orders (`orders.go`): `Pay`, `ListOrders`, `GetOrder`; admin (`admin.go`): `AdminCreateProduct`, `AdminChangeOrderStatus`, `AdminCreateOrder`, `AdminListUsers`, `AdminCreateUser`, `AdminUpdateUser`, `AdminDeleteUser`, `AdminConfirmUser` ✅ 2026-11-26
- [x] Shared request helper: marshal body, set `Authorization`, decode JSON, map non-2xx to a typed `APIError{Status int; Message string}` — `do(ctx, method, path, in, out)`: marshal, headers, send, `*APIError{Status, Message}` for any status ≥ 300, decode (nothing for `204` or a nil `out`) ✅ 2026-11-26
- [x] Domain DTO structs (can live here or in a shared `internal/domain` types file — pick one, document it) — **decision: the types live in `apiclient`, one file per feature, next to their methods** (the TUIs reach the server only over HTTP, so the client has its own mirror of the API contract; the server's DTOs are private to `handler` and `domain` has no JSON tags) ✅ 2026-11-26

## Done when
- A throwaway `main` (or a test) does `Login` then `SearchProducts` and prints results ✅ `live_test.go` (skipped unless `API_URL`, `ADMIN_EMAIL`, `ADMIN_PASSWORD` are set) walks through the real API: admin login, search, product by id, create a customer, cart, invalid and valid payment, orders, status changes, admin order, `403`/`409`/`401` cases, logout
- `APIError` carries the server's `{"error": ...}` message and status ✅ (`Error()` returns the message; callers use `errors.As` for the status)
- Both `cmd/client` and `cmd/admin` import only this package to reach the server ⏳ to check when the TUIs exist

## Notes / gotchas
- Keep it dumb: no retries, no caching, no logging — the TUI decides what to do with errors.
- `http.Client` with a sane `Timeout`.
- This package is the seam that lets Dev A and Dev B build TUIs in parallel — freeze the method signatures early even if bodies are stubbed.
- **API gap found and fixed while writing the client:** `GET /products/...` returned only the `PDT-` id, but the cart calls need the internal product id, so a searched product could not be added to the cart. `Product` now also carries `id` (server DTO, client type, contract doc, tests).
- `Card.String()` hides the number, so a card printed or logged by accident does not leak.
- `client_test.go` covers `do` (headers, token, body, `APIError`, `204`, nil `out`, bad JSON, unreachable server, timeout, cancelled context; a deliberately reintroduced `return nil` after a failed send made three tests fail); each feature file has its own `_test.go` with a fake server (`httptest`).
- Run the live test: start the server, then `API_URL=http://localhost:8080 ADMIN_EMAIL=… ADMIN_PASSWORD=… go test ./internal/apiclient -run Live -v` (it creates `apiclient-*@example.com` accounts and a paid order; delete the orders, then the users, afterwards).
