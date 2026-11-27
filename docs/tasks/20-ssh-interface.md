# Task 20 — SSH interface via wish

**Priority:** 20 · **Owner:** Both · **Block:** 6 · **Status:** done 2026-11-27
**Blocked by:** [Task 18](18-client-tui.md), [Task 19](19-admin-tui.md)

## Goal
Expose both TUIs over SSH so every feature is reachable via an SSH client, per the subject.

## Depends on
- [Task 18](18-client-tui.md) (client TUI), [Task 19](19-admin-tui.md) (admin TUI)

## Scope
- [x] `internal/ssh`: a `wish` server (`charm.land/wish/v2`) with the bubbletea middleware
- [x] Port `:2222` → runs the `internal/tui/client` program; port `:2223` → runs the `internal/tui/admin` program (two `wish.NewServer` instances, or one with routing)
- [x] No SSH public-key auth — accept all connections (`ssh.PublicKeyAuth` returning true / password auth noop). SSH is transport only; the TUI login is the gate.
- [x] Host key: generate/persist one under a gitignored path, or ephemeral per run (document which)
- [x] Started by `cmd/server` alongside the HTTP server (goroutine), addresses from `SSH_CLIENT_ADDR` / `SSH_ADMIN_ADDR`
- [x] The SSH-hosted programs use the **same** `apiclient` pointing at `http://localhost:8080` (or configured)

## Done when
- `ssh -p 2222 localhost` → client TUI; full client story works (login → search → cart → pay → orders)
- `ssh -p 2223 localhost` → admin TUI; full admin story works
- Terminal binaries (`cmd/client`, `cmd/admin`) still work unchanged

## Notes / gotchas
- `wish` is a Charmbracelet project → allowed.
- bubbletea over SSH needs the PTY from the session; the wish bubbletea middleware handles this — pass the same `tea.Program` factory the terminal binary uses.
- Compose: expose 2222/2223 from the `go` (or a dedicated `server`) service if you run the server in a container for the demo.

## Progress notes
- 2026-11-27: `internal/ssh/server.go` (`Start`, `NewClientServer`, `NewAdminServer`, `perSession`, `APIURL`), config (`SSH_CLIENT_ADDR`, `SSH_ADMIN_ADDR`, `SSH_HOST_KEY_PATH`), `cmd/server` starts both servers before the HTTP server. wish v2 API: `charm.land/wish/v2` + `wish/v2/bubbletea` (needs a PTY), `activeterm`, `logging`, `recover`; the SSH library is `charm.land/ssh` and the test helper `charm.land/wish/v2/testsession`.
- No SSH auth option is set, so wish accepts every connection; the TUI login is the gate (decided in docs/02).
- Design choices: one `apiclient` per session; token revoked when the app ends (first version waited for the connection to close, which left the token alive when the user quit with the connection still open, caught by a test); host key persisted in a gitignored `.ssh/`; busy port = startup error.
- Tests (`internal/ssh/server_test.go`, real SSH connections with a PTY against a fake API): client and admin apps served, login over SSH reaches the API with that session's token, admin works for an admin and refuses a customer, two sessions never share a login, closing the terminal / quitting the app revokes the token, logout then close revokes once, no PTY is refused, a busy port is reported. Mutation checks (no revoke, one shared client) each made the right tests fail. The race detector could not be run: the Alpine container has no C compiler.
- Checked with the real `ssh -p 2222` / `ssh -p 2223` in tmux: the full customer story (login, products, cart, pay, orders, logout, quit) and the admin (orders list with the order just paid, status form, users). Throwaway user, order and email deleted by id afterwards.
- `go get` also bumped golang.org/x/exp, sync, sys and text (indirect) in go.mod.

