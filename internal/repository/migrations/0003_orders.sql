CREATE TABLE orders (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    business_id TEXT UNIQUE NOT NULL,
    -- No ON DELETE CASCADE: an order is a business record, so a user who has orders cannot be deleted.
    user_id BIGINT NOT NULL REFERENCES users(id),
    -- BSK- id of the paid cart; NULL for orders created by an administrator.
    basket_id TEXT,
    status TEXT NOT NULL CHECK (status IN ('en attente', 'payé', 'en cours de livraison', 'livré', 'annulé')),
    -- The application requires a reason if and only if the status is 'annulé'.
    cancel_reason TEXT,
    total_ttc_cents BIGINT NOT NULL CHECK (total_ttc_cents >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX orders_user_created_idx ON orders (user_id, created_at DESC);

-- A snapshot of what was bought: later changes to a product do not alter its orders.
CREATE TABLE order_items (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    order_id BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    product_id BIGINT REFERENCES products(id) ON DELETE SET NULL,
    name_snapshot TEXT NOT NULL,
    unit_ht_cents BIGINT NOT NULL CHECK (unit_ht_cents >= 0),
    unit_ttc_cents BIGINT NOT NULL CHECK (unit_ttc_cents >= 0),
    qty INTEGER NOT NULL CHECK (qty > 0)
);

CREATE INDEX order_items_order_idx ON order_items (order_id);

-- One row per status change; the first row (from_status NULL) is the creation.
CREATE TABLE order_status_history (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    order_id BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    from_status TEXT,
    to_status TEXT NOT NULL,
    reason TEXT,
    changed_by BIGINT NOT NULL REFERENCES users(id),
    changed_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX order_status_history_order_idx ON order_status_history (order_id);
