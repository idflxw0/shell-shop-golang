# Task 18 — Client TUI

**Priority:** 18 · **Owner:** Dev A · **Block:** 5 · **Status:** not started
**Blocked by:** [Task 17](17-api-client-package.md), [Task 12](12-cart-endpoints.md), [Task 15](15-order-endpoints-client-and-admin.md)

## Goal
The full client experience in `cmd/client`, using bubbletea + bubbles + huh + lipgloss over `apiclient`.

## Depends on
- [Task 17](17-api-client-package.md) (apiclient), [Task 12](12-cart-endpoints.md) (cart), [Task 15](15-order-endpoints-client-and-admin.md) (orders)

## Scope
- [ ] `internal/tui/client`: root bubbletea model with a screen stack / state enum
- [ ] Auth screens (huh forms): register, confirm (enter code), login, forgot/reset
- [ ] Product search: input + results list/table (bubbles), select → detail
- [ ] Cart screen: list lines, change qty, remove, show `total_ttc_cents` formatted `€`
- [ ] Payment: huh form (card number, MM, YYYY, CVC) → on success show the new order
- [ ] Order history: list (bubbles) + detail view with items + status + history
- [ ] lipgloss styling: consistent palette, header/footer, key hints; spinner during API calls; visible error banners
- [ ] `cmd/client/main.go`: `flag` for `-api` base URL (default `http://localhost:8080`), run the program

## Done when
- `docker compose exec go go run ./cmd/client` (server running) → register → confirm (code from Mailpit) → search → cart → pay → see order — all without leaving the TUI
- Errors from the API render as a banner, not a crash

## Notes / gotchas
- Import from `charm.land/bubbletea/v2`, `charm.land/bubbles/v2`, `charm.land/huh/v2`, `charm.land/lipgloss/v2` — **v2 only**; most online tutorials are v1 and won't compile as-is.
- API calls must be `tea.Cmd`s returning messages — never block `Update`.
- huh forms integrate into bubbletea via `huh.Form` as a model; drive it from your root `Update`.
- Format money in the view layer only (`fmt.Sprintf("%d,%02d €", c/100, c%100)`).
- Keep the model small enough that both devs can read it before the defense.
