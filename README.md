# Shell Shop

A command-line e-commerce platform written in Go. Customers browse, search, fill a cart, pay and follow their orders; administrators manage orders, products and users. Both applications are terminal UIs built with [Charmbracelet](https://charm.land) (bubbletea, bubbles, huh, lipgloss), and both are also reachable over **SSH**.

```
 terminal            terminal             ssh -p 2222        ssh -p 2223
 cmd/client          cmd/admin            (client app)       (admin app)
     \                  |                      |                  /
      \                 |                      |                 /
       +----------------+----------+-----------+----------------+
                                    |   internal/apiclient (typed HTTP client)
                                    v
                         HTTP API  (net/http, no framework)
                                    |
                         service -> domain <- repository
                                    |
                              PostgreSQL (database/sql)
```

The API server is the **only** process that touches the database. Both TUIs, in the terminal or over SSH, go through it.

## What it does

| Area | Features |
|---|---|
| Account | Register, confirm with a one-time 6-digit code (15 min), log in / out, reset a forgotten password |
| Catalog | Search by name, description, category or price (HT or TTC) |
| Cart | Add, change quantity, remove; total TTC; shipping is always free; one cart per account (`BSK-…` id) |
| Payment | Card number, expiry, CVC (no payment provider); creates a `CMD-…` order from a snapshot of the cart |
| Orders | History with status and date, detail with lines and status history |
| Admin: orders | List all orders (filter by customer), change status along the allowed transitions (a reason is required to cancel), create an order for a customer |
| Admin: products | List, search, add (`PDT-…` id) |
| Admin: users | List, search, create, edit, confirm, delete |
| SSH | The client app on port 2222 and the admin app on port 2223, with every feature |

Order statuses: `en attente` → `payé` → `en cours de livraison` → `livré`; `annulé` (with a reason) is reachable from any status that is not final. Prices are stored in cents without VAT; the price with VAT (TTC) is `round(HT × 1.20)`.

## Requirements

**Docker** (with Compose) and **make**. Go is not needed on your machine: every Go command runs in the `go` container.

## Getting started

```sh
cp .env.example .env     # then change the passwords in it
make up                  # starts go + database + mailpit
make seed                # creates the administrator and the demo products
make run-server          # terminal 1: the HTTP API and the two SSH servers
```

Then, in other terminals, use the apps:

```sh
make run-client          # the customer app
make run-admin           # the administrator app
```

or over SSH (the apps ask for their own login, SSH does not authenticate anybody):

```sh
ssh -p 2222 localhost    # the customer app
ssh -p 2223 localhost    # the administrator app
```

If your SSH client complains that the host key changed after a restart, remove the old entry (`ssh-keygen -R "[localhost]:2222"`), or connect with `-o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null`.

**Accounts.** The administrator is `ADMIN_EMAIL` / `ADMIN_PASSWORD` from your `.env`. A customer registers from the client app: the confirmation code is sent by email, and the development mail server **Mailpit** shows every message at <http://localhost:8026>.

**Test card.** There is no payment provider. Any card number of 13 to 19 digits with a future expiry date and a 3 or 4 digit CVC is accepted, for example `4111 1111 1111 1111`, `12 / 2030`, `123`. The card details are checked and discarded: they are never stored or logged.

### Keys

| Screen | Keys |
|---|---|
| Menus and lists | `up` / `down` (or `k` / `j`), `enter` to choose, `esc` to go back, `q` to quit |
| Forms | `enter` or `down` next field, `up` or `shift+tab` previous field, `esc` back |
| Products (client) | `/` search, `a` add to the cart |
| Cart | `+` / `-` quantity, `d` remove, `p` pay |
| Admin orders | `f` filter by customer, `enter` detail, `s` change the status |
| Admin products and users | `/` search, `n` new, `e` edit (users), `c` confirm (users), `d` delete (users) |
| Anywhere | `ctrl+c` quits |

## Ports

| Host port | What |
|---|---|
| 8081 | HTTP API (container port 8080) |
| 2222 / 2223 | SSH: client app / admin app |
| 8026 | Mailpit web interface |
| 1026 | Mailpit SMTP |
| 5433 | PostgreSQL (container port 5432) |

If a port is already used on your machine, change the left-hand number in `compose.yaml`.

## Configuration

Environment variables, read from `.env` (see `.env.example`):

| Variable | Purpose | Default |
|---|---|---|
| `DATABASE_URL` | PostgreSQL DSN (required) | none |
| `TEST_DATABASE_URL` | database used by the tests | none |
| `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB`, `POSTGRES_DB_TEST` | read by Compose for the database service | see `.env.example` |
| `LISTEN_ADDR` | address of the HTTP API | `:8080` |
| `MAIL_PROVIDER` | `smtp` (Mailpit) or `log` (messages are printed in the server log, development only) | `smtp` |
| `SMTP_ADDR`, `MAIL_FROM` | mail server and sender | `mailpit:1025`, `no-reply@shop.local` |
| `ADMIN_EMAIL`, `ADMIN_PASSWORD` | administrator created by `make seed` | none |
| `SSH_CLIENT_ADDR`, `SSH_ADMIN_ADDR` | SSH listen addresses | `:2222`, `:2223` |
| `SSH_HOST_KEY_PATH` | SSH host key, created at the first start | `.ssh/shell_shop_ed25519` |

The `client` and `admin` programs take `-api <url>` (default `http://localhost:8080`, which is the server running in the same container).

## Tests

```sh
make test       # go test ./... in the container
make cover      # with coverage
make vet        # static checks
```

The repository tests run against a separate database (`TEST_DATABASE_URL`, created by `postgres/init-db.sh`), so the development data is never touched. The TUIs are tested without a terminal (`internal/tui/uitest`), and the SSH servers over real SSH connections (`internal/ssh`).

## Make targets

| Target | Description |
|---|---|
| `make up` / `make down` | Start / stop the compose services (database data is kept) |
| `make ps` / `make logs` | Container status / follow logs (`SERVICE=go` to target one) |
| `make sh` | Shell inside the `go` container |
| `make fmt` / `make vet` | Format / static checks |
| `make test` / `make cover` | Run the tests / with coverage |
| `make build` / `make tidy` | Compile all packages / sync `go.mod` |
| `make run-server` | Run the HTTP API and the SSH servers |
| `make seed` | Create the administrator and the demo products (safe to run again) |
| `make run-client` / `make run-admin` | Run the client / admin app |
| `make db` / `make db-query SQL="…"` | `psql` on the development database / run one query |
| `make db-reset` | Wipe the development database (development only) |
| `make dist` | Build the delivery archive `shell-shop.zip` |

Anything else: `make go ARGS="test ./internal/repository"`.

## Code layout

```
cmd/server          HTTP API, SSH servers, `seed` command
cmd/client          customer app (terminal)
cmd/admin           administrator app (terminal)

internal/domain     entities, business rules, errors and the interfaces of the repositories (imports nothing)
internal/service    use cases (accounts, catalog, cart, orders, user administration)
internal/repository database/sql repositories, migrations (internal/repository/migrations)
internal/handler    HTTP handlers, routes, middleware, request / response structs (one dto_*.go per feature)
internal/auth       password hashing, session tokens, verification codes
internal/mail       mail sending (SMTP / log)
internal/id         business ids (PDT-, BSK-, CMD-)
internal/apiclient  typed HTTP client used by both apps
internal/tui        bubbletea models: client, admin, ui (shared styles), uitest (test harness)
internal/ssh        wish SSH servers hosting the two apps
```

Imports only point inward: `handler` and `repository` depend on `service` / `domain`, never the other way round. The repository interfaces live in `domain`; each handler declares the small service interface it needs. See [docs/03-architecture.md](docs/03-architecture.md).

## Design choices worth knowing

- **Passwords** are hashed with PBKDF2 and a per-user salt; comparisons are constant-time.
- **Sessions** are opaque random tokens; only their SHA-256 hash is stored. Logging out, or a password reset, ends the sessions.
- **Confirmation and reset codes** are random, valid 15 minutes, stored hashed, and never written to the server log. Login, "forgot password" and "resend code" never reveal whether an email has an account.
- **Money** is integer cents. An order is an immutable **snapshot** of the cart at payment time (name and prices as they were), so later changes to a product never rewrite history. Payment, order creation and emptying the cart happen in one database transaction.
- **Card data** is validated then discarded: never stored, never logged, never echoed in an error.
- **Authorisation:** another user's order answers 404, not 403. An administrator cannot delete or demote themselves, the last administrator is protected, and a user who has orders cannot be deleted.
- **SSH** is only a transport. Each SSH session gets its own API client, and its token is revoked when the app ends.

All decisions and their reasons are in [docs/02-decisions.md](docs/02-decisions.md).

## Documentation

[`docs/`](docs/README.md): overview, decisions, architecture, domain model, API contract, database schema, and the numbered task list that the project was built from.

## Troubleshooting

- **"address already in use"** when starting the server: another `make run-server` is still running (stop it), or another program uses 2222 / 2223 (see the ports above).
- **The server cannot reach the database:** run `make ps`; the `database` service must be `healthy`. After a reboot, run `make up` again.
- **No confirmation email:** open <http://localhost:8026>. In the client app, "Confirm my account" then `ctrl+r` asks for a new code.
- **Start again from scratch:** `docker compose down -v` (this deletes the database of this project), then `make up` and `make seed`.
