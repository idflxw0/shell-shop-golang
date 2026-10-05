# Task 19 — Admin TUI

**Priority:** 19 · **Owner:** Dev B · **Block:** 5 · **Status:** not started
**Blocked by:** Task 17, Task 15, Task 16, Task 11

## Goal
The full admin experience in `cmd/admin`, same stack as the client TUI, over `apiclient`.

## Depends on
- Task 17 (apiclient), Task 15 (orders), Task 16 (users), Task 11 (products)

## Scope
- [ ] `internal/tui/admin`: root bubbletea model + screen stack
- [ ] Login screen — reject non-admin (`role != "admin"` from the login response → show error, don't proceed)
- [ ] Users: list (filter by email), create (huh form), edit role/confirmed, confirm, delete (with a confirm prompt)
- [ ] Products: list, add (huh form: name, description, category, price HT in cents/€)
- [ ] Orders: list all (or by user), open detail, change status (select from the *allowed* next states + reason field when `annulé`), create order for a user (pick user + add product lines)
- [ ] lipgloss styling consistent with the client TUI; spinner + error banners
- [ ] `cmd/admin/main.go`: `flag -api`, run

## Done when
- `docker compose exec go go run ./cmd/admin` → admin login → do every admin action end-to-end
- A client account logging in here is rejected at the login screen

## Notes / gotchas
- Import from `charm.land/bubbletea/v2`, `charm.land/bubbles/v2`, `charm.land/huh/v2`, `charm.land/lipgloss/v2` — **v2 only**; most online tutorials are v1 and won't compile as-is.
- The status-change UI should only offer transitions `domain.CanTransition` allows — fetch/compute from the current status, don't show a free-text field.
- Reuse styling helpers with the client TUI (a shared `internal/tui/style` package is fine).
- Same rule: API calls as `tea.Cmd`, never block `Update`.
