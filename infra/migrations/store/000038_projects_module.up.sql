-- 000038_projects_module.up.sql
-- Milestone 1 of the Enterprise Projects module (IT Solutions, Interior, Electrical, CCTV, Software, Mixed).
-- All money uses NUMERIC(12,2); tenant-isolated inside each store database.

CREATE TABLE IF NOT EXISTS projects (
    id                     UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_number         VARCHAR(32) NOT NULL UNIQUE,
    quote_family_id        UUID NULL,
    name                   VARCHAR(200) NOT NULL,
    project_type           VARCHAR(32) NOT NULL DEFAULT 'IT_SOLUTIONS'
                           CHECK (project_type IN ('IT_SOLUTIONS', 'CCTV', 'NETWORK', 'INTERIOR', 'ELECTRICAL', 'SOFTWARE', 'WEBSITE', 'MIXED')),
    status                 VARCHAR(24) NOT NULL DEFAULT 'SURVEY'
                           CHECK (status IN ('SURVEY', 'PLANNING', 'WORKING', 'TESTING', 'HANDOVER', 'SUPPORT', 'ON_HOLD', 'CANCELLED')),
    customer_id            UUID NULL,
    manager_id             UUID NULL,
    company_name           VARCHAR(200) NOT NULL DEFAULT '',
    company_address        TEXT NOT NULL DEFAULT '',
    site_address           TEXT NOT NULL DEFAULT '',
    site_same_as_company   BOOLEAN NOT NULL DEFAULT TRUE,
    terms                  TEXT NOT NULL DEFAULT '',
    contract_value         NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (contract_value >= 0),
    retention_pct          NUMERIC(5,2) NOT NULL DEFAULT 5 CHECK (retention_pct >= 0 AND retention_pct <= 100),
    start_date             DATE NULL,
    deadline               DATE NULL,
    handover_date          DATE NULL,
    internal_notes         TEXT NOT NULL DEFAULT '',
    portal_enabled         BOOLEAN NOT NULL DEFAULT FALSE,
    portal_pin_hash        TEXT NOT NULL DEFAULT '',
    portal_failed_attempts INTEGER NOT NULL DEFAULT 0,
    portal_locked_at       TIMESTAMPTZ NULL,
    created_at             TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at             TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Prevents duplicate projects from any revision of the same quotation family.
CREATE UNIQUE INDEX IF NOT EXISTS idx_projects_quote_family_unique
    ON projects (quote_family_id) WHERE quote_family_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_projects_status ON projects (status);
CREATE INDEX IF NOT EXISTS idx_projects_manager ON projects (manager_id);

CREATE TABLE IF NOT EXISTS project_contacts (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id  UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name        VARCHAR(150) NOT NULL,
    designation VARCHAR(100) NOT NULL DEFAULT '',
    phone       VARCHAR(40) NOT NULL DEFAULT '',
    email       VARCHAR(160) NOT NULL DEFAULT '',
    note        TEXT NOT NULL DEFAULT '',
    sort_order  INTEGER NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_project_contacts_project ON project_contacts (project_id, sort_order);

CREATE TABLE IF NOT EXISTS project_team (
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    staff_id   UUID NOT NULL,
    role       VARCHAR(40) NOT NULL DEFAULT 'MEMBER',
    added_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (project_id, staff_id)
);

CREATE TABLE IF NOT EXISTS project_items (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id         UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    line_type          VARCHAR(24) NOT NULL DEFAULT 'MATERIAL'
                       CHECK (line_type IN ('MATERIAL', 'LABOR', 'SUBCONTRACT', 'LOGISTICS', 'OTHER')),
    source             VARCHAR(24) NOT NULL DEFAULT 'SUPPLIER'
                       CHECK (source IN ('SUPPLIER', 'STOCK', 'SITE_BUY')),
    variant_id         UUID NULL,
    description        TEXT NOT NULL,
    brand              VARCHAR(100) NOT NULL DEFAULT '',
    model              VARCHAR(100) NOT NULL DEFAULT '',
    unit               VARCHAR(32) NOT NULL DEFAULT 'pcs',
    qty                NUMERIC(12,3) NOT NULL DEFAULT 1 CHECK (qty > 0),
    waste_pct          NUMERIC(5,2) NOT NULL DEFAULT 0 CHECK (waste_pct >= 0 AND waste_pct <= 100),
    quoted_unit_price  NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (quoted_unit_price >= 0),
    cost_unit_price    NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (cost_unit_price >= 0),
    chosen_supplier_id UUID NULL,
    delivered_qty      NUMERIC(12,3) NOT NULL DEFAULT 0 CHECK (delivered_qty >= 0),
    billed_qty         NUMERIC(12,3) NOT NULL DEFAULT 0 CHECK (billed_qty >= 0),
    is_variation       BOOLEAN NOT NULL DEFAULT FALSE,
    variation_status   VARCHAR(24) NOT NULL DEFAULT 'NONE'
                       CHECK (variation_status IN ('NONE', 'PENDING', 'APPROVED', 'REJECTED')),
    sort_order         INTEGER NOT NULL DEFAULT 0,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_project_items_project ON project_items (project_id, sort_order);

-- Append-only supplier price comparison matrix history
CREATE TABLE IF NOT EXISTS project_supplier_quotes (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id     UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    item_id        UUID NOT NULL REFERENCES project_items(id) ON DELETE CASCADE,
    supplier_name  VARCHAR(160) NOT NULL,
    supplier_id    UUID NULL,
    unit_price     NUMERIC(12,2) NOT NULL CHECK (unit_price >= 0),
    lead_time_days INTEGER NOT NULL DEFAULT 0 CHECK (lead_time_days >= 0),
    is_chosen      BOOLEAN NOT NULL DEFAULT FALSE,
    note           TEXT NOT NULL DEFAULT '',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_project_supplier_quotes_item ON project_supplier_quotes (item_id, created_at DESC);

CREATE TABLE IF NOT EXISTS project_activity_log (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    actor_id   TEXT NOT NULL DEFAULT '',
    actor_name TEXT NOT NULL DEFAULT '',
    action     VARCHAR(80) NOT NULL,
    detail     TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_project_activity_project ON project_activity_log (project_id, created_at DESC);
