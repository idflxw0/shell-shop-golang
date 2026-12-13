# 02 — Decisions

Every settled decision, with the reasoning so any team member can defend it. Keep this file current — it is the defense script.

## Teacher answers (2026-10-05)

B1, B2 and B3 below were open questions; all are now settled.

### B1. Database driver — ✅ answered
> Le sujet impose `database/sql` « sans aucun autre framework ». Un driver PostgreSQL est indispensable. Peut-on utiliser `github.com/jackc/pgx/v5` uniquement comme driver (via `database/sql`, sans son API propre), ou faut-il rester sur `lib/pq` ? Un driver compte-t-il comme un « framework » interdit ?

- **Answer:** `pgx` is allowed. The teacher also listed as allowed: SQL drivers, `golang.org/x/crypto`, and a JSON Web Token library.
- **Decision:** `github.com/jackc/pgx/v5/stdlib`, used only through `database/sql` (no pgx-specific API).

### B2. Email sending — ✅ answered
> Pour l'authentification (code de confirmation, réinitialisation de mot de passe), on doit envoyer des e-mails. En dev on utilise Mailpit via `net/smtp` (stdlib). En prod on voudrait appeler l'API REST de Resend directement avec `net/http` (une simple requête POST, pas de SDK). Est-ce accepté, ou attendez-vous que la partie e-mail soit entièrement simulée (code affiché en logs) ?

- **Answer:** use **Mailpit in dev and in prod**; in prod the Mailpit web UI is reached through a subdomain.
- **Decision:** no Resend. The `Mailer` interface keeps two implementations: `smtp` (Mailpit via `net/smtp`) and `log`. [Task 06](tasks/06-mailer-abstraction.md) is unblocked.

### B3. Deliverable format (settled: a ZIP archive, see the subject)
> Le livrable est bien une archive ZIP déposée sur MyGES, et non un lien Git ?
- Explicit penalty line in the subject. Confirm once.

## Locked decisions

### Language / runtime
- **Go 1.27, in Docker, for everyone.** `go.mod` → `go 1.27`. Host Go version is irrelevant; all `go` commands run via `docker compose`.
- **Password hashing = `crypto/pbkdf2` (stdlib, Go 1.24+).** `pbkdf2.Key(sha256.New, []byte(password), salt, iterations, 32)`, per-user random 16-byte salt from `crypto/rand`, fixed iteration count constant. `golang.org/x/crypto` is allowed (B1) but not needed: stdlib covers it.

### HTTP / framework boundary
- API server uses **`net/http`** only, including the Go 1.22+ `ServeMux` method+pattern routing.
- **No** web framework, router lib, ORM, or CLI framework. CLI arg parsing = stdlib `flag`. See [03-architecture.md](03-architecture.md).

### Persistence
- **PostgreSQL in Docker**, accessed only through `database/sql`.
- Migrations = plain numbered `.sql` files + a ~40-line runner tracking applied files in `schema_migrations`. No goose/golang-migrate.
- A second **test database** is created by `postgres/init-db.sh`.
- Postgres features used (all "just SQL"): `CHECK` constraints for enums, `UNIQUE` indexes, a `GENERATED ALWAYS AS ... STORED` column for `price_ttc_cents`, `BIGINT GENERATED ALWAYS AS IDENTITY` PKs.

### Money / TVA
- **Integer cents everywhere** (`*_cents BIGINT`), currency EUR.
- **TVA fixed at 20%** (France only). One constant `TVARate = 0.20`.
- `TTC = round_half_up(HT_cents × 120 / 100)`. HT is canonical; TTC is a generated column.

### Auth
- **Opaque session token** (32 random bytes, base64url), stored **hashed** (`sha256`) in a `sessions` table with `expires_at`. A JWT library is allowed (B1) but not used: opaque tokens are revocable (logout, password reset) and keep the role fresh per request.
- Login/admin share one `/auth/login`; `users.role` is `client` | `admin`; admin routes behind a `requireAdmin` middleware (403 for clients).
- First admin created by a `cmd/server seed` subcommand from `ADMIN_EMAIL` / `ADMIN_PASSWORD`.

### Email flows
- Dev: **Mailpit** via `net/smtp` (`SMTP_ADDR=mailpit:1025`), web UI at `:8025` inside the Docker network, published on host port **8026** (host 8025/1025 are often taken by other projects).
- Prod: **Mailpit too** (B2), same `net/smtp` path; its web UI is exposed on a subdomain behind a reverse proxy. Mailpit catches every email (nothing is delivered to real inboxes), so the UI **must be protected** (Mailpit `MP_UI_AUTH` basic auth) — otherwise anyone could read every confirmation and reset code.
- Confirmation + reset codes: random **6-digit**, **15-minute** expiry, **single-use**, invalidated on use; resend is throttled. Codes also logged server-side.

### Cart / orders
- **One active cart per user** (`carts.user_id` UNIQUE), created lazily. After successful payment: items cleared **and a fresh `BSK-` id assigned**; the order stores the paid basket's id in `orders.basket_id`. So each `BSK-` id identifies exactly one paid basket.
- **Payment through a gateway (2026-11-30).** The teacher asked for Stripe test mode with stripe-go (a new allowed dependency). `domain.PaymentGateway` has two implementations in `internal/payment`: `Local` (no provider, default) and `Stripe` (`PAYMENT_PROVIDER=stripe`, key must start with `sk_test_`). Stripe refuses raw card numbers unless support enables them, so the typed number only selects Stripe's matching test payment method (4242… accepted, 4000 0000 0000 0002 declined, ...); it is never sent. The order is created after the charge inside the same database transaction; if storing the order fails after a successful charge, the payment is refunded. The PaymentIntent id is kept in `orders.payment_ref`.
- **A payment is charged once and finished once started (2026-12-13).** The cart row is locked (`SELECT ... FOR UPDATE`) before it is read, so two payments at once from the same account charge once: the second waits, then finds the cart empty. After the card is validated, the work no longer stops if the client hangs up (`context.WithoutCancel`, 30 s limit); the refund uses its own context. Reproduced before the fix: two charges and two orders; and a charge with no order and a failed refund.
- **Every cart change waits for a payment in progress (2026-12-13).** Each write touches the `carts` row first, in one transaction, so it takes the same row lock as the payment. Without it a quantity raised during a payment was accepted, then cleared with the cart. Request bodies are also limited to 1 MiB and slow requests time out, as the API is public.
- **Payment creates the order directly in `payé`** (card validated synchronously, no async processor) — `en attente` is used for admin-created orders. Be ready to justify this at the defense.
- **Order = immutable snapshot**: `order_items` store name + unit HT + unit TTC + qty captured at payment time (not just a product FK).
- Post-creation, **only `status` changes**, and only by an admin. Client order view is **read-only**.
- `order_status_history` row written on every status change (audit).
- **Status state machine** in [04-domain-model.md](04-domain-model.md#order-status-state-machine). `livré` and `annulé` are terminal; `annulé` requires a reason.
- Admin can create an order for any user **without a cart**.

### Product search
- One `q` param: case-insensitive substring (`ILIKE`) on name / description / category; if `q` parses as a number, also match `price_ht_cents` or `price_ttc_cents` exactly.
- Optional structured filters: `category`, `min_price`, `max_price` (cents).

### Charmbracelet
- Use the **v2** libraries under `charm.land`: `charm.land/bubbletea/v2`, `bubbles/v2`, `huh/v2`, `lipgloss/v2`, `wish/v2`. Never the v1 `github.com/charmbracelet/...` paths. See [03-architecture.md](03-architecture.md#charmbracelet-versions).

### SSH
- **`wish`** (Charmbracelet) = transport only. **No SSH key auth** — accept connections, the app's own login gates everything.
- Two ports: **2222 = client TUI**, **2223 = admin TUI**, hosting the exact same bubbletea programs.

### Scope discipline
- No stock/inventory, no product images, no categories table, no self-service order cancellation (not in the subject). Adding unrequested features risks the "non-respect des fonctionnalités" penalty.

## Deliverable
- **ZIP archive** on MyGES (not a git link). Contents: code, `README`, `docker-compose.yaml`, `Dockerfile`, `migrations/`, `docs/`. Exclude `.cache/`, `.config/`, built binaries, `.env`.

### Logs and secrets (2026-11-27)
- Card details, tokens, passwords and one-time codes are never written to the server log (a test covers the codes). `MAIL_PROVIDER=log` is the one development exception: it prints the whole message, code included.
- The delivery archive is built by `make dist` from the files git considers part of the project, so `.env`, `.ssh/`, caches and binaries cannot be included by mistake.

