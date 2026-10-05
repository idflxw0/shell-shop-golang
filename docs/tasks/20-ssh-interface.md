# Task 20 — SSH interface via wish

**Priority:** 20 · **Owner:** Both · **Block:** 6 · **Status:** not started
**Blocked by:** [Task 18](18-client-tui.md), [Task 19](19-admin-tui.md)

## Goal
Expose both TUIs over SSH so every feature is reachable via an SSH client, per the subject.

## Depends on
- [Task 18](18-client-tui.md) (client TUI), [Task 19](19-admin-tui.md) (admin TUI)

## Scope
- [ ] `internal/ssh`: a `wish` server (`charm.land/wish/v2`) with the bubbletea middleware
- [ ] Port `:2222` → runs the `internal/tui/client` program; port `:2223` → runs the `internal/tui/admin` program (two `wish.NewServer` instances, or one with routing)
- [ ] No SSH public-key auth — accept all connections (`ssh.PublicKeyAuth` returning true / password auth noop). SSH is transport only; the TUI login is the gate.
- [ ] Host key: generate/persist one under a gitignored path, or ephemeral per run (document which)
- [ ] Started by `cmd/server` alongside the HTTP server (goroutine), addresses from `SSH_CLIENT_ADDR` / `SSH_ADMIN_ADDR`
- [ ] The SSH-hosted programs use the **same** `apiclient` pointing at `http://localhost:8080` (or configured)

## Done when
- `ssh -p 2222 localhost` → client TUI; full client story works (login → search → cart → pay → orders)
- `ssh -p 2223 localhost` → admin TUI; full admin story works
- Terminal binaries (`cmd/client`, `cmd/admin`) still work unchanged

## Notes / gotchas
- `wish` is a Charmbracelet project → allowed.
- bubbletea over SSH needs the PTY from the session; the wish bubbletea middleware handles this — pass the same `tea.Program` factory the terminal binary uses.
- Compose: expose 2222/2223 from the `go` (or a dedicated `server`) service if you run the server in a container for the demo.
