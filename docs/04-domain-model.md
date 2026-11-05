# 04 — Domain model

## Entities

### User
| Field | Notes |
|---|---|
| `id` | internal BIGINT identity |
| `username` | unique, shown in the shop instead of the email |
| `first_name`, `last_name` | required at registration |
| `email` | unique, case-insensitive |
| `password_hash`, `password_salt` | pbkdf2-sha256, per-user 16-byte salt |
| `role` | `client` \| `admin` |
| `confirmed` | bool; login refused until true |
| `created_at` | |

Related: `verification_codes` (purpose `confirm` \| `reset`, `code_hash`, `expires_at`, `used_at`), `sessions` (`token_hash`, `expires_at`).

### Product
| Field | Notes |
|---|---|
| `id` | internal |
| `business_id` | `PDT-XXXXXX`, unique |
| `name`, `description`, `category` | text; all three searchable |
| `price_ht_cents` | BIGINT, canonical |
| `price_ttc_cents` | **generated** `= round_half_up(price_ht_cents * 1.20)`, STORED, indexed |
| `created_at` | |

### Cart (panier)
| Field | Notes |
|---|---|
| `id` | internal |
| `user_id` | **UNIQUE** — one active cart per user |
| `business_id` | `BSK-XXXXXX`, unique — **regenerated after every payment** so each paid basket has its own id |
| `updated_at` | |

Lines: `cart_items(cart_id, product_id, qty CHECK qty > 0)`, PK `(cart_id, product_id)`.
Total: `sum(product.price_ttc_cents * qty)`. Shipping always free — no shipping fields.

### Order (commande)
| Field | Notes |
|---|---|
| `id` | internal |
| `business_id` | `CMD-XXXXXX`, unique |
| `user_id` | owner (a client; set by admin when created on their behalf) |
| `basket_id` | the `BSK-…` id of the cart that was paid; NULL for admin-created orders |
| `status` | enum, see state machine below |
| `cancel_reason` | text, required iff status = `annulé` |
| `total_ttc_cents` | snapshot total |
| `created_at` | order date |

Lines: `order_items(order_id, product_id NULLABLE, name_snapshot, unit_ht_cents, unit_ttc_cents, qty)`.
**Snapshot rationale:** products change (price, name, deletion) after purchase; an order must record what was actually bought at what price. `product_id` is kept for reference but nullable.

Audit: `order_status_history(order_id, from_status, to_status, reason, changed_by, changed_at)` — one row per status change.

## Money / TVA

- Store integer **cents**, EUR.
- `const TVARate = 0.20` (single source).
- `TTC_cents = (HT_cents * 120 + 50) / 100` (round half up), implemented as the SQL generated column and mirrored by a Go helper for tests.
- All API money fields are `*_cents` integers. Formatting to `12,34 €` happens only in the TUI.

## Business id format

`PREFIX + "-" + 6 chars` (matches the subject's examples `BSK-1KH8E7`, `CMD-1F2S8B`, `PDT-7D2K8N`), chars from Crockford base32 (`0-9A-Z` minus `I L O U`), drawn from `crypto/rand`.
Prefixes: `PDT` product, `BSK` cart, `CMD` order.
Uniqueness enforced by a UNIQUE index; generator retries on conflict.

## Order status state machine

States: `en attente`, `payé`, `en cours de livraison`, `livré`, `annulé`.

| From | Allowed → |
|---|---|
| `en attente` | `payé`, `annulé` |
| `payé` | `en cours de livraison`, `annulé` |
| `en cours de livraison` | `livré`, `annulé` |
| `livré` | *(terminal)* |
| `annulé` | *(terminal)* |

Rules:
- `→ annulé` **requires** a non-empty `reason`.
- Payment ([Task 14](tasks/14-payment-and-order-creation.md)) creates the order directly in `payé`.
- Admin-created orders ([Task 15](tasks/15-order-endpoints-client-and-admin.md)) start in `en attente` unless the admin sets another non-terminal status.
- Any disallowed transition → `400` with the allowed set.
- Every accepted transition writes an `order_status_history` row.

## Cart lifecycle

1. User adds first item → cart row created lazily (`BSK-` id assigned).
2. User edits quantities / removes items freely.
3. `POST /cart/pay` validates the card, snapshots all lines into a new order (`payé`, `CMD-` id, `basket_id` = the cart's current `BSK-` id), then **deletes the cart_items** and **assigns the cart a fresh `BSK-` id** (cart row stays, ready for reuse).
4. Order is now immutable except for admin status changes.
