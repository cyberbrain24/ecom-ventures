-- 000033_checkout_idempotency.up.sql
-- Stores idempotency keys for storefront checkout to prevent duplicate orders on retries/double-clicks.

CREATE TABLE IF NOT EXISTS checkout_idempotency_keys (
    idempotency_key VARCHAR(255) PRIMARY KEY,
    order_number    VARCHAR(100) NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_checkout_idempotency_created_at
    ON checkout_idempotency_keys (created_at);
