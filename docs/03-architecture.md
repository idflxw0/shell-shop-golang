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
internal/domain   entities, business rules (TTC calc, status state machine, validation), sentinel errors, and the repository/service interfaces. Imports nothing from the project; no json tags
internal/service  use cases (AuthService, CartService, OrderService...); depends on domain interfaces only
internal/repository  database/sql: connection, migration runner, repository implementations of the domain interfaces
internal/id       business-id generator (PDT-/BSK-/CMD-)
internal/handler  http handlers (thin), routing (net/http ServeMux), middleware, and the request/response structs with their mapping to domain (`dto_auth.go`, `dto_catalog.go`, `dto_cart.go`, `dto_order.go`: one file per feature, same package)
internal/auth     pbkdf2 hashing, session token generation
internal/mail     Mailer interface + smtp (Mailpit) / log impls
internal/payment  domain.PaymentGateway implementations: local (no provider) and Stripe test mode (stripe-go)
internal/apiclient  typed HTTP client used by both TUIs
internal/tui/client   bubbletea models for the client app
internal/tui/admin    bubbletea models for the admin app
internal/tui/ui       styles and helpers shared by both TUIs (Euros, Window, form keys, error text)
internal/tui/uitest   test harness: runs any tea.Model without a terminal
internal/ssh      wish server wiring (hosts tui/client and tui/admin)

internal/repository/migrations/   0001_*.sql, 0002_*.sql, ... applied in order at server start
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
| `github.com/stripe/stripe-go/v86` (teacher-approved, 2026-11-30): Stripe test mode, only in `internal/payment` | — |
| — | Anything else outside Charmbracelet |

## Request flow

```
TUI (terminal or SSH)
  └─ internal/apiclient   (typed methods, Bearer token)
       └─ HTTP/JSON
            └─ internal/handler      (ServeMux → middleware: auth, requireAdmin → handler → dto)
                 └─ internal/service    (use cases)
                      └─ internal/domain      (entities, rules, interfaces)
                           ▲
                           └─ internal/repository   (database/sql, implements the domain interfaces)
                                └─ PostgreSQL
```

## Layers and dependency rules

Clean-architecture style, adapted to Go. Imports only point inward:

| Layer | Package | May import | Must never import |
|---|---|---|---|
| Entities + contracts | `internal/domain` | stdlib only | any other project package |
| Use cases | `internal/service` | `domain` | `handler`, `repository`, `net/http`, `database/sql` |
| Delivery (HTTP) | `internal/handler` | `service`, `domain` | `repository`, `database/sql` |
| Persistence | `internal/repository` | `domain` | `service`, `handler` |
| Wiring | `cmd/server` | everything | — |

- **Repository interfaces live in `domain`** (`UserRepository`, `SessionRepository`, ...). Go interfaces are satisfied implicitly, so `repository` implements them without importing anything extra and the dependency points inward.
- **Service interfaces are declared by their consumer.** The small `authService` interface a handler needs lives in `internal/handler`, because its methods use `service` types (`RegisterInput`, `LoginResult`) and `domain` must not import `service`. The real `*service.AuthService` satisfies it, and handler tests pass a fake.
- **Wiring is manual** in `cmd/server/main.go`: `repository.NewUserRepo(db)` → `service.NewAuthService(repo)` → `handler.NewAuthHandler(svc)`. No DI container.
- **DTOs** (with `json` tags) live in `internal/handler`, in one `dto_<feature>.go` file per feature (a separate `dto` package would force exporting every type for no benefit); `domain` entities carry no tags. Handlers map dto ⇄ domain.
- **Errors:** `domain` defines sentinel errors (`ErrNotFound`, `ErrEmailTaken`, ...). `repository` translates SQL errors into them; `handler` translates them into HTTP status codes.
- **`context.Context`** is the first parameter of every service and repository method (`QueryRowContext`, `ExecContext`).
- SQL lives only in `repository`; HTTP only in `handler`; business rules in `domain` / `service`.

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
- **One API client per session** (`perSession` in `internal/ssh/server.go`): two people connected at the same time never share a login. When the app ends (quit, closed terminal, dropped connection) the session's token is revoked on the API (`POST /auth/logout`), unless the user already logged out.
- The hosted apps call the API at the URL derived from `LISTEN_ADDR` (`:8080` becomes `http://localhost:8080`).
- A session without a terminal (`ssh host command`) is refused ("Requires an active PTY"); a panic in one session is logged and does not stop the server; idle sessions are closed after 30 minutes.
- **Host key:** generated at the first start in `SSH_HOST_KEY_PATH` (default `.ssh/shell_shop_ed25519`, gitignored) and reused afterwards, so clients do not see it change. Both ports use the same key.
- A busy SSH port stops the server at startup with a clear error (`ssh admin server: listen tcp :2223: bind: address already in use`).

## Config (env vars)

| Var | Purpose | Dev default |
|---|---|---|
| `LISTEN_ADDR` | API listen address | `:8080` |
| `DATABASE_URL` | Postgres DSN | from compose |
| `TEST_DATABASE_URL` | Postgres DSN for tests | from compose |
| `MAIL_PROVIDER` | `smtp` \| `log` | `smtp` |
| `SMTP_ADDR` | Mailpit SMTP (dev and prod) | `mailpit:1025` |
| `MAIL_FROM` | From address | `no-reply@shop.local` |
| `ADMIN_EMAIL` / `ADMIN_PASSWORD` | seed admin | set in `.env` |
| `SSH_CLIENT_ADDR` / `SSH_ADMIN_ADDR` | wish listen addrs | `:2222` / `:2223` |
| `SSH_HOST_KEY_PATH` | SSH host key file | `.ssh/shell_shop_ed25519` |
| `PAYMENT_PROVIDER` | `local` \| `stripe` | `local` |
| `STRIPE_SECRET_KEY` | Stripe **test** key (`sk_test_...`); live keys are refused | — |
