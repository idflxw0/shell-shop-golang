# Task 19 — Admin TUI

**Priority:** 19 · **Owner:** Dev B · **Block:** 5 · **Status:** done (login, menu, orders + status change, new order, products, users)
**Blocked by:** [Task 17](17-api-client-package.md), [Task 15](15-order-endpoints-client-and-admin.md), [Task 16](16-admin-user-management.md), [Task 11](11-product-endpoints.md)

## Goal
The full admin experience in `cmd/admin`, same stack as the client TUI, over `apiclient`.

## Depends on
- [Task 17](17-api-client-package.md) (apiclient), [Task 15](15-order-endpoints-client-and-admin.md) (orders), [Task 16](16-admin-user-management.md) (users), [Task 11](11-product-endpoints.md) (products)

## Scope
- [x] `internal/tui/admin`: root bubbletea model + screen stack — `model.go` (screens, menu, logout), `login.go` ✅ 2026-11-26
- [x] Login screen — reject non-admin (`role != "admin"` from the login response → show error, don't proceed): the customer's session is closed on the server at once (`closeSessionCmd`, silent so the banner stays) ✅ 2026-11-26
- [x] Users: list (filter by email), create (huh form), edit role/confirmed, confirm, delete (with a confirm prompt) — `users.go`: list (id, username, email, role, confirmed) with `/` search; `n` creates (email, username, names, password >= 8, role select, confirmed switch; `y`/`n` on the switch also submit); `e` edits the selected account in the same form, prefilled, and **only the changed fields are sent** ("Nothing changed." sends nothing; an empty password field keeps the current one); `c` confirms; `d` asks "Delete X? y: yes, any other key: no". Passwords are wiped from the model as soon as the form is submitted (a refused submit keeps the other answers). Server refusals (own account, last admin, user with orders, email taken) show in the banner ✅ 2026-11-27
- [x] Products: list, add (huh form: name, description, category, price HT in cents/€) — `catalog.go`: list (id, name, category, HT and TTC, description of the selected one) with `/` search; `n` opens the form (name and category required, description optional, price HT in euros typed as `12.5`, `12,50` or `12,50 €`, converted to cents by `parseEuros`; more than 0 and under 10 million); a refused submit keeps the answers; after creating, the whole list is reloaded with the new product selected and a message showing HT and TTC ✅ 2026-11-27
- [x] Orders: list all (or by user), open detail, change status (select from the *allowed* next states + reason field when `annulé`) — `orders.go`: list with owner, `f` filters by user id (erase it to see everybody), Enter opens the detail (shared `ui.RenderOrder` + customer id), `s` opens a form offering only `domain.AllowedTransitions(current)` and a reason field (a hidden second group, shown only for `annulé`); the list line is updated without a reload; a finished order says it cannot change; errors (including the 409 conflict) show in the banner ✅ 2026-11-26
- [x] Orders: create an order for a user (pick user + add product lines) — `neworder.go`, menu entry "New order": 3 steps. 1/3 customer (list of users, `/` searches with `?q=`), 2/3 products (`/` searches, Enter or `a` adds one, `-` removes one, a line is capped at 99, `c` continues, the lines are kept when going back), 3/3 confirm (starting status = every non-final status, default `en attente`; Enter creates). Then the new order is shown with `ui.RenderOrder`; a server error shows in the banner and the form stays so it can be retried ✅ 2026-11-27
- [ ] lipgloss styling consistent with the client TUI; spinner + error banners
- [x] `cmd/admin/main.go`: `flag -api`, run ✅ 2026-11-26

## Done when
- `docker compose exec go go run ./cmd/admin` → admin login → do every admin action end-to-end
- A client account logging in here is rejected at the login screen

## Notes / gotchas
- Import from `charm.land/bubbletea/v2`, `charm.land/bubbles/v2`, `charm.land/huh/v2`, `charm.land/lipgloss/v2` — **v2 only**; most online tutorials are v1 and won't compile as-is.
- The status-change UI should only offer transitions `domain.CanTransition` allows — fetch/compute from the current status, don't show a free-text field.
- Styling and helpers are shared with the client TUI in `internal/tui/ui` (styles, `Euros`, `Truncate`, `Window`, `Required`, `FormKeyMap`, `ErrorText`); the test harness is in `internal/tui/uitest` (generic over `tea.Model`: `Type`, `Press`, `Settle` with held messages, `Deliver`).
- Same rule: API calls as `tea.Cmd`, never block `Update`.

## Progress notes
- 2026-11-26: the menu lists Orders / Products / Users / Log out; the three screens say "... is not available yet." until built (temporary, remove when the last one lands). Checked in tmux: a customer is refused with a banner, the admin reaches the menu, logout returns to the login form.
- 2026-11-26: API gap closed. Correction of an earlier note: an admin could already read any order (`GET /orders/{id}`); only the list was missing. Added `GET /admin/orders` (`?user_id=` optional) through all layers: `OrderRepository.ListAll(ctx, *int64)`, `OrderAdminService.List`, `OrderHandler.ListAll`, route, `apiclient.AdminListOrders`; `OrderSummary` now has `user_id`. Tests: repository (real DB), service, handler (200, filter, 400, 403, 500) and client. Checked live as admin: list, filter, bad filter.
- 2026-11-26: `renderOrder` moved to `ui.RenderOrder` (shared by the client receipt, the client order detail and the admin detail). Checked in tmux with a throwaway customer and an order created for them: list, filter, detail, en attente -> payé -> annulé (empty reason refused), then a cancelled order refuses `s`; rows deleted by id afterwards.
- 2026-11-27: new order checked in tmux (throwaway customer found by search, 2 products with a duplicate add, status payé): the order in the database had the same total (5880) and 2 lines as the screen estimated; rows deleted by id. Mutation check on the tests (cap and quantity mapping broken on purpose) made exactly the two relevant tests fail.
- 2026-11-27: products checked in tmux (empty name and bad price refused, then `12,50` created: stored as 1250 HT / 1500 TTC, selected in the list); the product was deleted by id. Mutation check (cents conversion and payload broken on purpose) made the three relevant tests fail.
- 2026-11-27: users checked in tmux on one throwaway account (create not confirmed, confirm, edit the last name only, delete prompt, delete): all worked; the account was removed through the TUI. Not tried live on purpose: deleting or demoting the real admin (the server rules are covered by its own tests, and a bug would have cost the real account). My live check of "another key cancels the prompt" and of the password hash was broken by a bad SQL query (`password_hash` is `bytea`); both are covered by unit tests. Mutation checks (send every field, delete without asking, keep the password) each made the right tests fail.
- All menu entries are built, so the temporary "... is not available yet." message was removed from the admin menu.

**2026-11-30 — category list.** In the new product form the category is a `huh` Select of the categories the products already use (taken from the last unfiltered load, so a search does not shrink it), plus "+ New category...". Choosing that entry opens a separate "New category" page (`updateCategoryForm`): the name comes back to the form, which moves on to the description. An existing name typed in another case keeps its stored spelling. There is no categories table: a category exists as soon as a product uses it, so a new one that is never saved with a product is forgotten. The products tables got a header row (`ui.Header`).
