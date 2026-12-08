# 05 — API contract

Base URL: `http://localhost:8081` from the host (the container itself listens on `:8080`, so the TUIs started inside the `go` container use `http://localhost:8080`). All bodies JSON. Auth via `Authorization: Bearer <token>`.
Money fields are integer **cents**. Errors: `{ "error": "message" }` with an appropriate 4xx/5xx status.

Write this file's endpoints down before coding handlers — it is the parallelization boundary between Dev A (server) and the `apiclient` / TUI work.

## Auth

| Method | Path | Auth | Request | Response |
|---|---|---|---|---|
| POST | `/auth/register` | — | `{email, password, username, first_name, last_name}` | `201 {user_id}` — creates unconfirmed user, sends confirm code |
| POST | `/auth/confirm` | — | `{email, code}` | `200` — marks user confirmed |
| POST | `/auth/confirm/resend` | — | `{email}` | `202` — throttled |
| POST | `/auth/login` | — | `{email, password}` | `200 {token, role}` — 403 if not confirmed |
| POST | `/auth/logout` | user | — | `204` |
| POST | `/auth/password/forgot` | — | `{email}` | `200` always (no user enumeration) |
| POST | `/auth/password/reset` | — | `{email, code, new_password}` | `200` — invalidates all sessions |

## Products

| Method | Path | Auth | Request / Query | Response |
|---|---|---|---|---|
| GET | `/products/search` | user | `?q=&category=&min_price=&max_price=` | `200 {products: [Product]}` |
| GET | `/products/{business_id}` | user | — | `200 Product` |
| POST | `/admin/products` | admin | `{name, description, category, price_ht_cents}` | `201 Product` — generates `PDT-` id |

`Product = {id, business_id, name, description, category, price_ht_cents, price_ttc_cents, created_at}`

Search semantics: `q` → `ILIKE '%q%'` on name/description/category; if `q` parses as an integer it also matches `price_ht_cents = q` or `price_ttc_cents = q`. `category` exact. `min_price`/`max_price` compare `price_ttc_cents`.

## Cart

| Method | Path | Auth | Request | Response |
|---|---|---|---|---|
| GET | `/cart` | user | — | `200 Cart` |
| POST | `/cart/items` | user | `{product_id, qty}` | `200 Cart` — adds or increments |
| PATCH | `/cart/items/{product_id}` | user | `{qty}` | `200 Cart` — `qty <= 0` removes the line |
| DELETE | `/cart/items/{product_id}` | user | — | `200 Cart` |
| POST | `/cart/pay` | user | `{card_number, exp_month, exp_year, cvc}` | `201 Order` — validates card, charges it through the payment gateway (`PAYMENT_PROVIDER`: `local` or Stripe test mode; `402` if the card is declined, `502` if Stripe fails), creates order (records the cart's `BSK-` id as `basket_id`), clears cart, rotates the cart's `BSK-` id |

`Cart = {business_id, items: [{product_id, business_id, name, unit_ttc_cents, qty, line_ttc_cents}], total_ttc_cents}`

## Orders

| Method | Path | Auth | Request | Response |
|---|---|---|---|---|
| GET | `/orders` | user | — | `200 {orders: [OrderSummary]}` — caller's own. `OrderSummary` = `{business_id, user_id, status, total_ttc_cents, created_at}` |
| GET | `/orders/{business_id}` | user | — | `200 Order` — 404 if not caller's (admin may read any) |
| GET | `/admin/orders` | admin | `?user_id=` (optional) | `200 {orders: [OrderSummary]}` — everybody's orders, newest first; `400` if `user_id` is not a positive number |
| PATCH | `/admin/orders/{business_id}/status` | admin | `{status, reason?}` | `200 Order` — validates transition; `reason` required for `annulé` |
| POST | `/admin/orders` | admin | `{user_id, items: [{product_id, qty}], status?}` | `201 Order` — built without a cart |

`Order = {business_id, basket_id, user_id, status, cancel_reason, total_ttc_cents, created_at, items: [{name_snapshot, unit_ht_cents, unit_ttc_cents, qty}], history: [{from, to, reason, changed_by, changed_at}]}`

## Admin — users

| Method | Path | Auth | Request | Response |
|---|---|---|---|---|
| GET | `/admin/users` | admin | `?q=` | `200 {users: [User]}` |
| POST | `/admin/users` | admin | `{email, password, username, first_name, last_name, role, confirmed?}` | `201 User` |
| PATCH | `/admin/users/{id}` | admin | `{email?, username?, first_name?, last_name?, role?, confirmed?, password?}` | `200 User` |
| DELETE | `/admin/users/{id}` | admin | — | `204` |
| POST | `/admin/users/{id}/confirm` | admin | — | `200 User` |

`User = {id, username, first_name, last_name, email, role, confirmed, created_at}` — never returns hash/salt.

## Health

| Method | Path | Response |
|---|---|---|
| GET | `/healthz` | `200 {status:"ok"}` |
