-- 000039_projects_m2.up.sql
-- Milestone 2 of the Enterprise Projects module:
-- Partial POs, numbered Delivery Challans (DC-1, DC-2...), Payment Milestones,
-- Daily Install Logs, Reversible Expenses, R2 Files, and Client Portal Messages.

CREATE TABLE IF NOT EXISTS project_purchase_orders (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id    UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    po_number     VARCHAR(32) NOT NULL UNIQUE,
    supplier_name VARCHAR(160) NOT NULL,
    supplier_id   UUID NULL,
    status        VARCHAR(24) NOT NULL DEFAULT 'DRAFT'
                  CHECK (status IN ('DRAFT', 'SENT', 'PARTIAL', 'RECEIVED', 'CANCELLED')),
    total_amount  NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (total_amount >= 0),
    paid_amount   NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (paid_amount >= 0),
    expected_date DATE NULL,
    notes         TEXT NOT NULL DEFAULT '',
    created_by    TEXT NOT NULL DEFAULT '',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_project_pos_project ON project_purchase_orders (project_id, created_at DESC);

CREATE TABLE IF NOT EXISTS project_purchase_order_items (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    po_id        UUID NOT NULL REFERENCES project_purchase_orders(id) ON DELETE CASCADE,
    item_id      UUID NOT NULL REFERENCES project_items(id) ON DELETE RESTRICT,
    qty          NUMERIC(12,3) NOT NULL CHECK (qty > 0),
    unit_cost    NUMERIC(12,2) NOT NULL CHECK (unit_cost >= 0),
    line_total   NUMERIC(12,2) NOT NULL CHECK (line_total >= 0),
    received_qty NUMERIC(12,3) NOT NULL DEFAULT 0 CHECK (received_qty >= 0),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_project_po_items_po ON project_purchase_order_items (po_id);
CREATE INDEX IF NOT EXISTS idx_project_po_items_item ON project_purchase_order_items (item_id);

CREATE TABLE IF NOT EXISTS project_challans (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id      UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    challan_seq     INTEGER NOT NULL CHECK (challan_seq > 0),
    challan_number  VARCHAR(24) NOT NULL,
    direction       VARCHAR(16) NOT NULL DEFAULT 'DELIVERY'
                    CHECK (direction IN ('DELIVERY', 'RETURN', 'WASTAGE')),
    challan_date    DATE NOT NULL DEFAULT CURRENT_DATE,
    received_by     VARCHAR(160) NOT NULL DEFAULT '',
    vehicle_info    VARCHAR(160) NOT NULL DEFAULT '',
    signed_file_key TEXT NOT NULL DEFAULT '',
    notes           TEXT NOT NULL DEFAULT '',
    created_by      TEXT NOT NULL DEFAULT '',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (project_id, challan_seq),
    UNIQUE (project_id, challan_number)
);

CREATE INDEX IF NOT EXISTS idx_project_challans_project ON project_challans (project_id, challan_seq DESC);

CREATE TABLE IF NOT EXISTS project_challan_items (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    challan_id UUID NOT NULL REFERENCES project_challans(id) ON DELETE CASCADE,
    item_id    UUID NOT NULL REFERENCES project_items(id) ON DELETE RESTRICT,
    qty        NUMERIC(12,3) NOT NULL CHECK (qty > 0),
    note       TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_project_challan_items_challan ON project_challan_items (challan_id);
CREATE INDEX IF NOT EXISTS idx_project_challan_items_item ON project_challan_items (item_id);

CREATE TABLE IF NOT EXISTS project_payment_milestones (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id  UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    stage       VARCHAR(24) NOT NULL DEFAULT 'PROGRESS'
                CHECK (stage IN ('ADVANCE', 'PROGRESS', 'HANDOVER', 'RETENTION')),
    label       VARCHAR(160) NOT NULL,
    due_amount  NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (due_amount >= 0),
    paid_amount NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (paid_amount >= 0),
    due_date    DATE NULL,
    invoice_ref VARCHAR(64) NOT NULL DEFAULT '',
    status      VARCHAR(24) NOT NULL DEFAULT 'PENDING'
                CHECK (status IN ('PENDING', 'PARTIAL', 'PAID')),
    notes       TEXT NOT NULL DEFAULT '',
    sort_order  INTEGER NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_project_milestones_project ON project_payment_milestones (project_id, sort_order ASC);

CREATE TABLE IF NOT EXISTS project_install_logs (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id   UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    log_date     DATE NOT NULL,
    headcount    INTEGER NOT NULL DEFAULT 0 CHECK (headcount >= 0),
    progress_pct NUMERIC(5,2) NOT NULL DEFAULT 0 CHECK (progress_pct >= 0 AND progress_pct <= 100),
    work_done    TEXT NOT NULL DEFAULT '',
    blocker_note TEXT NOT NULL DEFAULT '',
    photo_keys   JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_by   TEXT NOT NULL DEFAULT '',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (project_id, log_date)
);

CREATE INDEX IF NOT EXISTS idx_project_install_logs_project ON project_install_logs (project_id, log_date DESC);

-- Reversal-never-delete financial ledger for field/site expenses
CREATE TABLE IF NOT EXISTS project_expenses (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id      UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    category        VARCHAR(24) NOT NULL DEFAULT 'CONVEYANCE'
                    CHECK (category IN ('CONVEYANCE', 'FOOD', 'ACCOMMODATION', 'WAGES', 'TOOLS', 'LOCAL_BUY', 'OTHER')),
    amount          NUMERIC(12,2) NOT NULL CHECK (amount > 0),
    expense_date    DATE NOT NULL DEFAULT CURRENT_DATE,
    description     TEXT NOT NULL DEFAULT '',
    receipt_key     TEXT NOT NULL DEFAULT '',
    status          VARCHAR(24) NOT NULL DEFAULT 'SUBMITTED'
                    CHECK (status IN ('SUBMITTED', 'VERIFIED', 'APPROVED', 'REVERSED')),
    submitted_by    TEXT NOT NULL DEFAULT '',
    approved_by     TEXT NOT NULL DEFAULT '',
    reversed_by_id  TEXT NOT NULL DEFAULT '',
    reversed_reason TEXT NOT NULL DEFAULT '',
    reversed_at     TIMESTAMPTZ NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_project_expenses_project ON project_expenses (project_id, expense_date DESC);

CREATE TABLE IF NOT EXISTS project_files (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id        UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    category          VARCHAR(32) NOT NULL DEFAULT 'OTHER'
                      CHECK (category IN ('PO', 'DESIGN', 'SITE_PHOTO', 'SIGNED_DC', 'CONTRACT', 'OTHER')),
    title             VARCHAR(200) NOT NULL,
    file_key          TEXT NOT NULL,
    mime_type         VARCHAR(120) NOT NULL DEFAULT '',
    size_bytes        BIGINT NOT NULL DEFAULT 0 CHECK (size_bytes >= 0),
    is_client_visible BOOLEAN NOT NULL DEFAULT FALSE,
    uploaded_by       TEXT NOT NULL DEFAULT '',
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_project_files_project ON project_files (project_id, created_at DESC);

CREATE TABLE IF NOT EXISTS project_portal_messages (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id   UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    sender_type  VARCHAR(16) NOT NULL CHECK (sender_type IN ('CLIENT', 'STAFF')),
    sender_name  VARCHAR(160) NOT NULL DEFAULT '',
    message_type VARCHAR(32) NOT NULL DEFAULT 'COMMENT'
                 CHECK (message_type IN ('COMMENT', 'CHANGE_REQUEST', 'PROBLEM', 'EXTRA_WORK_APPROVAL')),
    body         TEXT NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_project_portal_messages_project ON project_portal_messages (project_id, created_at ASC);
