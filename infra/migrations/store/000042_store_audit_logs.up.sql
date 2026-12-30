-- 000042_store_audit_logs.up.sql
-- Immutable store-level Deletion & Audit Logs (tenant-isolated per store DB).

CREATE TABLE IF NOT EXISTS store_audit_logs (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    action         VARCHAR(16) NOT NULL CHECK (action IN ('DELETE', 'UPDATE', 'CREATE')),
    module_name    VARCHAR(80) NOT NULL DEFAULT '',
    record_id      VARCHAR(120) NOT NULL DEFAULT '',
    record_label   VARCHAR(200) NOT NULL DEFAULT '',
    actor_id       TEXT NOT NULL DEFAULT '',
    actor_email    TEXT NOT NULL DEFAULT '',
    actor_role     VARCHAR(40) NOT NULL DEFAULT '',
    request_method VARCHAR(12) NOT NULL DEFAULT '',
    request_path   TEXT NOT NULL DEFAULT '',
    ip_address     VARCHAR(64) NOT NULL DEFAULT '',
    user_agent     VARCHAR(255) NOT NULL DEFAULT '',
    status_code    INTEGER NOT NULL DEFAULT 0,
    snapshot       JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_store_audit_logs_created ON store_audit_logs (created_at DESC);
CREATE INDEX IF NOT EXISTS idx_store_audit_logs_action_created ON store_audit_logs (action, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_store_audit_logs_module ON store_audit_logs (module_name, created_at DESC);
