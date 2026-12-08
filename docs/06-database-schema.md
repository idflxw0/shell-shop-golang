# 06 — Database schema

PostgreSQL, accessed only through `database/sql`. All prices are `BIGINT` cents.

## Migration runner

- Files: `internal/repository/migrations/NNNN_name.sql`, zero-padded, applied in filename order, embedded in the binary with `//go:embed` (it cannot reach outside the `store` package folder).
- Runner (in `internal/repository`): on server start, `CREATE TABLE IF NOT EXISTS schema_migrations (version TEXT PRIMARY KEY, applied_at TIMESTAMPTZ DEFAULT now())`, then for each file not in the table, execute it inside a transaction and record the version. ~40 lines, no external lib.
- Idempotent: re-running the server re-applies nothing.
- Test DB (`TEST_DATABASE_URL`, created by `postgres/init-db.sh`) gets the same runner in test setup.

## Tables

### `users`
| Column | Type | Constraints |
|---|---|---|
| `id` | BIGINT | `GENERATED ALWAYS AS IDENTITY PRIMARY KEY` |
| `username` | TEXT | `UNIQUE NOT NULL` |
| `first_name` | TEXT | `NOT NULL` |
| `last_name` | TEXT | `NOT NULL` |
| `email` | TEXT | `UNIQUE NOT NULL`, stored lower-cased (or `CITEXT`) |
| `password_hash` | BYTEA | `NOT NULL` |
| `password_salt` | BYTEA | `NOT NULL` |
| `role` | TEXT | `NOT NULL CHECK (role IN ('client','admin'))` |
| `confirmed` | BOOLEAN | `NOT NULL DEFAULT false` |
| `created_at` | TIMESTAMPTZ | `NOT NULL DEFAULT now()` |
| `updated_at` | TIMESTAMPTZ | `NOT NULL DEFAULT now()` (not maintained by the app yet) |

### `sessions`
| Column | Type | Constraints |
|---|---|---|
| `token_hash` | BYTEA | `PRIMARY KEY` (sha256 of the opaque token) |
| `user_id` | BIGINT | `NOT NULL REFERENCES users(id) ON DELETE CASCADE` |
| `created_at` | TIMESTAMPTZ | `NOT NULL DEFAULT now()` |
| `expires_at` | TIMESTAMPTZ | `NOT NULL` |

Index: `(user_id)`.

### `verification_codes`
| Column | Type | Constraints |
|---|---|---|
| `id` | BIGINT | identity PK |
| `user_id` | BIGINT | `NOT NULL REFERENCES users(id) ON DELETE CASCADE` |
| `purpose` | TEXT | `NOT NULL CHECK (purpose IN ('confirm','reset'))` |
| `code_hash` | BYTEA | `NOT NULL` (sha256 of the 6-digit code) |
| `expires_at` | TIMESTAMPTZ | `NOT NULL` |
| `used_at` | TIMESTAMPTZ | nullable |

Index: `(user_id, purpose)`.

### `products`
| Column | Type | Constraints |
|---|---|---|
| `id` | BIGINT | identity PK |
| `business_id` | TEXT | `UNIQUE NOT NULL` (`PDT-…`) |
| `name` | TEXT | `NOT NULL` |
| `description` | TEXT | `NOT NULL DEFAULT ''` |
| `category` | TEXT | `NOT NULL DEFAULT ''` |
| `price_ht_cents` | BIGINT | `NOT NULL CHECK (price_ht_cents >= 0)` |
| `price_ttc_cents` | BIGINT | `GENERATED ALWAYS AS ((price_ht_cents * 120 + 50) / 100) STORED` |
| `created_at` | TIMESTAMPTZ | `NOT NULL DEFAULT now()` |

Indexes: `(category)`, `(price_ttc_cents)`; optionally a trigram / `lower()` index on `name` for search (plain `ILIKE` is fine at this scale).

### `carts`
| Column | Type | Constraints |
|---|---|---|
| `id` | BIGINT | identity PK |
| `user_id` | BIGINT | `UNIQUE NOT NULL REFERENCES users(id) ON DELETE CASCADE` |
| `business_id` | TEXT | `UNIQUE NOT NULL` (`BSK-…`), regenerated after each payment |
| `updated_at` | TIMESTAMPTZ | `NOT NULL DEFAULT now()` |

### `cart_items`
| Column | Type | Constraints |
|---|---|---|
| `cart_id` | BIGINT | `NOT NULL REFERENCES carts(id) ON DELETE CASCADE` |
| `product_id` | BIGINT | `NOT NULL REFERENCES products(id)` |
| `qty` | INTEGER | `NOT NULL CHECK (qty > 0)` |
| | | `PRIMARY KEY (cart_id, product_id)` |

### `orders`
| Column | Type | Constraints |
|---|---|---|
| `id` | BIGINT | identity PK |
| `business_id` | TEXT | `UNIQUE NOT NULL` (`CMD-…`) |
| `user_id` | BIGINT | `NOT NULL REFERENCES users(id)` |
| `basket_id` | TEXT | nullable — `BSK-…` of the paid cart; NULL for admin-created orders |
| `payment_ref` | TEXT | nullable — the payment at Stripe (`pi_…`); NULL for admin-created orders and with `PAYMENT_PROVIDER=local` (migration 0004) |
| `status` | TEXT | `NOT NULL CHECK (status IN ('en attente','payé','en cours de livraison','livré','annulé'))` |
| `cancel_reason` | TEXT | nullable; app enforces "required iff status = annulé" |
| `total_ttc_cents` | BIGINT | `NOT NULL` |
| `created_at` | TIMESTAMPTZ | `NOT NULL DEFAULT now()` |

Index: `(user_id, created_at DESC)`.

### `order_items`
| Column | Type | Constraints |
|---|---|---|
| `id` | BIGINT | identity PK |
| `order_id` | BIGINT | `NOT NULL REFERENCES orders(id) ON DELETE CASCADE` |
| `product_id` | BIGINT | `NULL REFERENCES products(id) ON DELETE SET NULL` |
| `name_snapshot` | TEXT | `NOT NULL` |
| `unit_ht_cents` | BIGINT | `NOT NULL` |
| `unit_ttc_cents` | BIGINT | `NOT NULL` |
| `qty` | INTEGER | `NOT NULL CHECK (qty > 0)` |

### `order_status_history`
| Column | Type | Constraints |
|---|---|---|
| `id` | BIGINT | identity PK |
| `order_id` | BIGINT | `NOT NULL REFERENCES orders(id) ON DELETE CASCADE` |
| `from_status` | TEXT | nullable (null = order creation) |
| `to_status` | TEXT | `NOT NULL` |
| `reason` | TEXT | nullable |
| `changed_by` | BIGINT | `NOT NULL REFERENCES users(id)` |
| `changed_at` | TIMESTAMPTZ | `NOT NULL DEFAULT now()` |

## Migration plan

| File | Adds |
|---|---|
| `0001_auth.sql` | `users`, `sessions`, `verification_codes` |
| `0002_catalog.sql` | `products`, `carts`, `cart_items` |
| `0003_orders.sql` | `orders`, `order_items`, `order_status_history` |

Seed data (admin + sample products) is inserted by `cmd/server seed`, **not** a migration.
