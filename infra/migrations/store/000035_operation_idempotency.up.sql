-- 000035_operation_idempotency.up.sql
-- Shared idempotency table for sensitive store-level operations (payment initiation, courier dispatch).

CREATE TABLE IF NOT EXISTS api_idempotency_keys (
    scope           VARCHAR(64) NOT NULL,
    idempotency_key VARCHAR(255) NOT NULL,
    response_json   JSONB,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (scope, idempotency_key)
);

CREATE INDEX IF NOT EXISTS idx_api_idempotency_created_at
    ON api_idempotency_keys (created_at);
