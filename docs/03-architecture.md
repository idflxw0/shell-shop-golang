# 03 — Architecture

## Runtime

Go **1.27** inside the course container (`golang:1.27.0-alpine3.24`, non-root `go` user). Every `go` command runs via `docker compose`. Nothing depends on the host toolchain.

## Charmbracelet versions

The subject says "Utiliser charm.land". The current Charmbracelet modules are **v2** and live under `charm.land` (verified from each repo's `go.mod`):

| Library | Import path |
|---|---|
| Bubble Tea | `charm.land/bubbletea/v2` |
| Bubbles | `charm.land/bubbles/v2` |
| Huh | `charm.land/huh/v2` |
| Lip Gloss | `charm.land/lipgloss/v2` |
| Wish | `charm.land/wish/v2` |

Do **not** use the old `github.com/charmbracelet/...` v1 paths — v1 and v2 APIs differ, and tutorials online are often v1. Check the v2 docs/examples when writing TUI code.

## Module layout

```
cmd/server        HTTP API + `seed` subcommand + SSH (wish) host
cmd/client        client TUI binary
cmd/admin         admin TUI binary

internal/config   env-var config loader (os.Getenv), no viper
internal/store    database/sql: connection, migration runner, repositories
internal/domain   entities + business rules (TTC calc, status state machine, validation)
internal/id       business-id generator (PDT-/BSK-/CMD-)
internal/api      http handlers, routing (net/http ServeMux), middleware, JSON
internal/auth     pbkdf2 hashing, session token generation
internal/mail     Mailer interface + smtp (Mailpit) / log impls
internal/apiclient  typed HTTP client used by both TUIs
internal/tui/client   bubbletea models for the client app
internal/tui/admin    bubbletea models for the admin app
internal/ssh      wish server wiring (hosts tui/client and tui/admin)

internal/store/migrations/   0001_*.sql, 0002_*.sql, ... applied in order at server start
postgres/init-db.sh   creates the test database
docs/
```

## Allowed vs forbidden

| Allowed | Forbidden |
|---|---|
| Go stdlib: `net/http`, `database/sql`, `net/smtp`, `crypto/*`, `flag`, `encoding/json` | Web frameworks / routers: gin, echo, chi, gorilla/mux |
| `net/http` ServeMux 1.22+ routing (`"POST /orders/{id}"`) | ORMs: gorm; query helpers: sqlx |
| Charmbracelet **v2** via `charm.land`: `charm.land/bubbletea/v2`, `charm.land/bubbles/v2`, `charm.land/huh/v2`, `charm.land/lipgloss/v2`, `charm.land/wish/v2` | CLI frameworks: cobra, viper |
| Postgres **driver** `pgx/v5/stdlib`, via `database/sql` only (teacher-approved) | pgx's own API (`pgx.Conn`, `pgxpool`) |
| `golang.org/x/crypto`, a JWT library (teacher-approved; not used, see decisions) | — |
| — | Anything else outside Charmbracelet |

## Request flow

```
TUI (terminal or SSH)
  └─ internal/apiclient   (typed methods, Bearer token)
       └─ HTTP/JSON
            └─ internal/api    (ServeMux → handler → middleware: auth, requireAdmin)
                 └─ internal/domain   (rules, validation, state machine)
                      └─ internal/store   (database/sql repositories)
                           └─ PostgreSQL
```

The API server is the **only** process that touches the database. Both TUIs and both SSH ports go through the same API — that is what makes "toutes les fonctionnalités via SSH" nearly free.

## Auth model

- `POST /auth/login` → opaque token (32 random bytes, base64url). Server stores `sha256(token)` + `user_id` + `expires_at` in `sessions`.
- Every authenticated request: `Authorization: Bearer <token>` → middleware hashes it, looks up the session, loads the user (role read fresh from the row, not trusted from the token).
- `requireAdmin` middleware wraps admin routes.
- Logout deletes the session row. Password reset deletes all of the user's sessions.

## SSH

`wish` server (in `internal/ssh`, started by `cmd/server`):

- Port **2222** → runs the `internal/tui/client` bubbletea program.
- Port **2223** → runs the `internal/tui/admin` bubbletea program.
- Connections are accepted without public-key auth; SSH is only the transport. The bubbletea login screen is the real gate, using the same `apiclient` as the terminal binaries.

## Config (env vars)

| Var | Purpose | Dev default |
|---|---|---|
| `LISTEN_ADDR` | API listen address | `:8080` |
| `DATABASE_URL` | Postgres DSN | from compose |
| `TEST_DATABASE_URL` | Postgres DSN for tests | from compose |
| `MAIL_PROVIDER` | `smtp` \| `log` | `smtp` |
| `SMTP_ADDR` | Mailpit SMTP (dev and prod) | `mailpit:1025` |
| `MAIL_FROM` | From address | `no-reply@shop.local` |
| `APP_BASE_URL` | for links in emails | `http://localhost:8080` |
| `ADMIN_EMAIL` / `ADMIN_PASSWORD` | seed admin | set in `.env` |
| `SSH_CLIENT_ADDR` / `SSH_ADMIN_ADDR` | wish listen addrs | `:2222` / `:2223` |
