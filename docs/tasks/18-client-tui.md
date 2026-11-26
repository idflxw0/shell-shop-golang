# Task 18 — Client TUI

**Priority:** 18 · **Owner:** Dev A · **Block:** 5 · **Status:** done (login, welcome menu, register, confirm, forgot/reset, products, cart, payment, orders, logout)
**Blocked by:** [Task 17](17-api-client-package.md), [Task 12](12-cart-endpoints.md), [Task 15](15-order-endpoints-client-and-admin.md)

## Goal
The full client experience in `cmd/client`, using bubbletea + bubbles + huh + lipgloss over `apiclient`.

## Depends on
- [Task 17](17-api-client-package.md) (apiclient), [Task 12](12-cart-endpoints.md) (cart), [Task 15](15-order-endpoints-client-and-admin.md) (orders)

## Scope
- [x] `internal/tui/client`: root bubbletea model with a screen stack / state enum — `Model` with a `screen` enum (`screenLogin`, `screenHome` so far), the `apiclient.Client`, a `huh.Form`, a spinner and an error banner ✅ 2026-11-26
- [x] Auth screens (huh forms): register, confirm (enter code), login, forgot/reset — `welcome.go` (first screen: Log in / Create an account / Confirm my account / Forgot my password / Quit) and `account.go` (one generic screen for the 4 account forms, chosen by `accountKind`). Flow: register → confirm (email pre-filled, hint to Mailpit) → login (success message); forgot → reset → login. Ctrl+R on the confirm form resends the code. Esc goes back to the welcome menu; logout returns there too ✅ 2026-11-26
- [x] Product search: input + results list/table (bubbles), select → detail — `products.go`: opens with the whole catalog, `/` (or tab) gives the keyboard to a bubbles `textinput`, Enter runs `SearchProducts`, up/down or k/j move through a windowed list (10 rows), the selected product's `PDT-` id and description are shown under the list, `a` adds one unit to the cart (`AddCartItem` with the internal `id`) and shows the cart count and total, Esc goes back. Money is formatted only in the view (`format.go`: `euros`, `truncate`, `window`) ✅ 2026-11-26
- [x] Cart screen: list lines, change qty, remove, show `total_ttc_cents` formatted `€` — `cart.go`: opens with `GetCart`; up/down or k/j choose a line, `+`/`-` change the quantity (`-` stops at 1, `+` at 99), `d` removes the line, `p` pays (not built yet: shows a notice), Esc goes back; every command returns the updated cart, which replaces the displayed one (the totals always come from the server); keys are ignored while a request runs; the cursor is clamped after a removal ✅ 2026-11-26
- [x] Payment: huh form (card number, MM, YYYY, CVC) → on success show the new order — `payment.go`: `p` in a non-empty cart opens a huh form (card number, month, year, CVC hidden) with the total above; month and year must be numbers; Enter on the last field calls `apiclient.Pay` in a command; success shows the receipt (`screenReceipt`, `renderOrder` in `orders_view.go`, reused later by the Orders screen), failure shows the server's message in the banner with a fresh empty form and the cart kept; Esc returns to the cart. **The card details leave the model at once** (the form is replaced as soon as it completes, the values travel only inside the command) and a test checks they are neither on screen nor in the state ✅ 2026-11-26
- [x] Order history: list (bubbles) + detail view with items + status + history — `orders.go`: Orders in the menu loads `ListOrders` (newest first: id, status, total, date; windowed to 10 rows; "You have no orders yet." when empty); Enter loads `GetOrder` and shows the detail with `renderOrder` (lines, total, history); Esc returns to the list, then to the menu; keys are ignored while a request runs; errors show in the banner and the list stays ✅ 2026-11-26
- [ ] lipgloss styling: consistent palette, header/footer, key hints; spinner during API calls; visible error banners — started: `styles.go` (palette, title, help and error styles), spinner and error banner on the login screen
- [x] `cmd/client/main.go`: `flag` for `-api` base URL (default `http://localhost:8080`), run the program — `-api` flag, default `http://localhost:8080` ✅ 2026-11-26

## Done when
- `docker compose exec go go run ./cmd/client` (server running) → register → confirm (code from Mailpit) → search → cart → pay → see order — all without leaving the TUI
- Errors from the API render as a banner, not a crash

## Notes / gotchas
- Import from `charm.land/bubbletea/v2`, `charm.land/bubbles/v2`, `charm.land/huh/v2`, `charm.land/lipgloss/v2` — **v2 only**; most online tutorials are v1 and won't compile as-is.
- API calls must be `tea.Cmd`s returning messages — never block `Update`.
- huh forms integrate into bubbletea via `huh.Form` as a model; drive it from your root `Update`.
- Format money in the view layer only (`fmt.Sprintf("%d,%02d €", c/100, c%100)`).
- Keep the model small enough that both devs can read it before the defense.

## Progress notes (2026-11-26)
- Login screen works end to end: huh form (`Key("email")`/`Key("password")`, read with `form.GetString`, never `Value(&field)`, because the model is copied on every `Update`), `loginCmd` calls `apiclient.Login` in a `tea.Cmd`, `loginDoneMsg` comes back to `Update`, spinner while waiting, red banner with the server's message on failure (`errorText`), fresh form to retry.
- v2 facts to remember: `View()` returns `tea.View` (`tea.NewView(text)`, `AltScreen` is a field); key presses are `tea.KeyPressMsg` (`.String()` gives `"q"`, `"ctrl+c"`); a `huh.Form` is **not** a `tea.Model` (its `Update` returns a `huh.Model`, its `View` a string), so the root model drives it and checks `form.State` (`StateCompleted`, `StateAborted`); `q` quits only on screens without a text field.
- Tests (`model_test.go`) need no terminal: `settle` behaves like the Bubble Tea runtime (runs a command, delivers the messages it produces back to `Update`, drops timers). Huh only renders after `Init`'s messages were delivered, and moves between fields through messages it sends to itself, so tests must do the same.
- Checked for real in a tmux session: login screen, `email is required`, `invalid credentials` banner, hidden password, good login, `q`.
- Home menu (`home.go`): `menuItems` (Products, Cart, Orders, Log out), a `cursor` moved with up/down or k/j (bounded), `enter` selects; entries not built yet show "... is not available yet." until the next key. **Log out** is a command (`logoutCmd` → `logoutDoneMsg`): the screen returns to a fresh login form even if the server cannot be reached, because the API client forgets its token anyway. Checked in tmux: menu after login, arrows, notice, log out, log in again.
- A `productsState` struct holds the screen's state (input, items, cursor, typing, loading, notice) so `Model` does not grow field by field; while the search box has the keyboard, letters such as `a`, `q`, `j` are typed, not commands.
- The spinner is shared: its tick is kept alive while either `m.loading` or `m.products.loading` is true.
- Checked in tmux: catalog list, selection and description, search for "hoodie", add to cart (the row appears in `cart_items`), a search with no match, Esc back to the menu.
- Cart screen checked in tmux: lines and total after adding from the Products screen, `+`, removing a line, emptying the cart, `p` on an empty cart.
- Payment checked in tmux: the form with the total, an expired card (banner, empty form), a valid card (receipt with the `CMD-` id, `payé`, basket id, lines, total, history). The order was `payé` in the database.
- Test helper `settleHolding` holds back the login and payment answers so a test can inspect the model while the request is in progress.
- Every menu entry is now built, so the temporary "... is not available yet." notice was removed from `home.go`.
- Orders checked in tmux: the list with an existing order, buying through the TUI (products, cart, payment), the new order at the top of the list, its detail, and Esc twice.
- Forms (`formKeyMap` in `login.go`, used by the login and payment forms): the up arrow (and shift+tab) goes to the previous field, down (and tab, enter) to the next one; the answers are kept; going forward still requires a valid field; **down on the last field does not submit** (only Enter does); the footer says "up: previous field", because the huh help line is hidden and the key was otherwise undiscoverable. Note: a `*huh.Form` is shared by all copies of the `Model`, which is fine in the program but means tests must send keys one after another.
- Account forms: fields are bound to strings the model owns (`accountState.values`), because `huh.Form.GetString` is only filled when the form completes. Local checks (email has `@`, password >= 8, repeated password equal) run before any API call. After a submit the form is replaced at once, so passwords and codes never stay in the model; when the server refuses, the form comes back with the non-secret answers kept (`prefill`) and the banner shows the message.
- Checked in tmux with a throwaway account (code read from the Mailpit API): register → confirm → login → logout; the user, its code and its email were deleted by id afterwards.

