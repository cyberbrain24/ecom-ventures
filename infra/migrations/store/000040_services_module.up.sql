-- 000040_services_module.up.sql
-- Milestone 3: Enterprise Services, 6-Month Post-Handover SLA/AMC Contracts,
-- Unified Site Visits (linked explicitly to amc_visit_slots), Parts,
-- Reversible Field Expenses, and Serial-Linked Support Tickets.

CREATE TABLE IF NOT EXISTS amc_contracts (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    contract_number    VARCHAR(32) NOT NULL UNIQUE,
    project_id         UUID NULL REFERENCES projects(id) ON DELETE SET NULL,
    customer_id        UUID NULL,
    company_name       VARCHAR(200) NOT NULL DEFAULT '',
    site_address       TEXT NOT NULL DEFAULT '',
    service_type       VARCHAR(32) NOT NULL DEFAULT 'IT_SUPPORT'
                       CHECK (service_type IN ('IT_SUPPORT', 'CCTV', 'NETWORK', 'ELECTRICAL', 'INTERIOR', 'SOFTWARE', 'MIXED')),
    status             VARCHAR(24) NOT NULL DEFAULT 'ACTIVE'
                       CHECK (status IN ('DRAFT', 'ACTIVE', 'EXPIRING_SOON', 'EXPIRED', 'RENEWED', 'CANCELLED')),
    is_warranty_sla    BOOLEAN NOT NULL DEFAULT FALSE,
    billing_cycle      VARCHAR(24) NOT NULL DEFAULT 'INCLUDED'
                       CHECK (billing_cycle IN ('INCLUDED', 'MONTHLY', 'QUARTERLY', 'SEMI_ANNUAL', 'ANNUAL')),
    contract_value     NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (contract_value >= 0),
    included_visits    INTEGER NOT NULL DEFAULT 0 CHECK (included_visits >= 0),
    response_sla_hours INTEGER NOT NULL DEFAULT 24 CHECK (response_sla_hours > 0),
    start_date         DATE NOT NULL,
    end_date           DATE NOT NULL,
    renewed_from_id    UUID NULL REFERENCES amc_contracts(id) ON DELETE SET NULL,
    notes              TEXT NOT NULL DEFAULT '',
    created_by         TEXT NOT NULL DEFAULT '',
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (end_date >= start_date)
);

CREATE INDEX IF NOT EXISTS idx_amc_contracts_status_end ON amc_contracts (status, end_date);
CREATE INDEX IF NOT EXISTS idx_amc_contracts_project ON amc_contracts (project_id);

CREATE TABLE IF NOT EXISTS amc_visit_slots (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    amc_id         UUID NOT NULL REFERENCES amc_contracts(id) ON DELETE CASCADE,
    slot_seq       INTEGER NOT NULL CHECK (slot_seq > 0),
    scheduled_date DATE NOT NULL,
    status         VARCHAR(24) NOT NULL DEFAULT 'SCHEDULED'
                   CHECK (status IN ('SCHEDULED', 'COMPLETED', 'MISSED', 'CANCELLED')),
    completed_at   TIMESTAMPTZ NULL,
    notes          TEXT NOT NULL DEFAULT '',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (amc_id, slot_seq)
);

CREATE INDEX IF NOT EXISTS idx_amc_visit_slots_due ON amc_visit_slots (status, scheduled_date);

CREATE TABLE IF NOT EXISTS amc_bills (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    amc_id       UUID NOT NULL REFERENCES amc_contracts(id) ON DELETE CASCADE,
    bill_number  VARCHAR(32) NOT NULL UNIQUE,
    period_start DATE NOT NULL,
    period_end   DATE NOT NULL,
    due_date     DATE NOT NULL,
    amount       NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (amount >= 0),
    paid_amount  NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (paid_amount >= 0),
    status       VARCHAR(24) NOT NULL DEFAULT 'PENDING'
                 CHECK (status IN ('PENDING', 'INVOICED', 'PARTIAL', 'PAID', 'VOID')),
    invoice_ref  VARCHAR(64) NOT NULL DEFAULT '',
    notes        TEXT NOT NULL DEFAULT '',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_amc_bills_status_due ON amc_bills (status, due_date);

CREATE TABLE IF NOT EXISTS support_tickets (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ticket_number       VARCHAR(32) NOT NULL UNIQUE,
    project_id          UUID NULL REFERENCES projects(id) ON DELETE SET NULL,
    amc_id              UUID NULL REFERENCES amc_contracts(id) ON DELETE SET NULL,
    serial_number       VARCHAR(120) NOT NULL DEFAULT '',
    subject             VARCHAR(200) NOT NULL,
    description         TEXT NOT NULL DEFAULT '',
    priority            VARCHAR(16) NOT NULL DEFAULT 'MEDIUM'
                        CHECK (priority IN ('LOW', 'MEDIUM', 'HIGH', 'URGENT')),
    status              VARCHAR(24) NOT NULL DEFAULT 'OPEN'
                        CHECK (status IN ('OPEN', 'ASSIGNED', 'IN_PROGRESS', 'WAITING_PARTS', 'RESOLVED', 'CLOSED')),
    customer_name       VARCHAR(160) NOT NULL DEFAULT '',
    customer_phone      VARCHAR(40) NOT NULL DEFAULT '',
    assigned_staff_id   UUID NULL,
    assigned_staff_name VARCHAR(160) NOT NULL DEFAULT '',
    sla_due_at          TIMESTAMPTZ NULL,
    resolved_at         TIMESTAMPTZ NULL,
    resolution_note     TEXT NOT NULL DEFAULT '',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_support_tickets_status ON support_tickets (status, sla_due_at);
CREATE INDEX IF NOT EXISTS idx_support_tickets_serial ON support_tickets (serial_number) WHERE serial_number <> '';
CREATE INDEX IF NOT EXISTS idx_support_tickets_amc ON support_tickets (amc_id);

-- Unified site visits across Projects, AMC preventive maintenance, Warranty/SLA calls, and standalone repairs.
CREATE TABLE IF NOT EXISTS site_visits (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    visit_number        VARCHAR(32) NOT NULL UNIQUE,
    visit_type          VARCHAR(24) NOT NULL DEFAULT 'PM_AMC'
                        CHECK (visit_type IN ('SURVEY', 'INSTALL', 'PM_AMC', 'SLA_CALL', 'REPAIR', 'HANDOVER', 'INSPECTION')),
    project_id          UUID NULL REFERENCES projects(id) ON DELETE SET NULL,
    amc_id              UUID NULL REFERENCES amc_contracts(id) ON DELETE SET NULL,
    amc_slot_id         UUID NULL REFERENCES amc_visit_slots(id) ON DELETE SET NULL,
    ticket_id           UUID NULL REFERENCES support_tickets(id) ON DELETE SET NULL,
    assigned_staff_id   UUID NULL,
    assigned_staff_name VARCHAR(160) NOT NULL DEFAULT '',
    site_address        TEXT NOT NULL DEFAULT '',
    scheduled_date      DATE NOT NULL,
    status              VARCHAR(24) NOT NULL DEFAULT 'SCHEDULED'
                        CHECK (status IN ('SCHEDULED', 'IN_PROGRESS', 'COMPLETED', 'CANCELLED')),
    check_in_at         TIMESTAMPTZ NULL,
    check_out_at        TIMESTAMPTZ NULL,
    findings            TEXT NOT NULL DEFAULT '',
    work_done           TEXT NOT NULL DEFAULT '',
    customer_signed_by  VARCHAR(160) NOT NULL DEFAULT '',
    photo_keys          JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_by          TEXT NOT NULL DEFAULT '',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_site_visits_scheduled ON site_visits (status, scheduled_date);
CREATE INDEX IF NOT EXISTS idx_site_visits_project ON site_visits (project_id);
CREATE INDEX IF NOT EXISTS idx_site_visits_amc ON site_visits (amc_id);
CREATE INDEX IF NOT EXISTS idx_site_visits_slot ON site_visits (amc_slot_id);

CREATE TABLE IF NOT EXISTS site_visit_parts (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    visit_id      UUID NOT NULL REFERENCES site_visits(id) ON DELETE CASCADE,
    variant_id    UUID NULL,
    description   TEXT NOT NULL,
    serial_number VARCHAR(120) NOT NULL DEFAULT '',
    qty           NUMERIC(12,3) NOT NULL DEFAULT 1 CHECK (qty > 0),
    unit_cost     NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (unit_cost >= 0),
    unit_price    NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (unit_price >= 0),
    is_billable   BOOLEAN NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_site_visit_parts_visit ON site_visit_parts (visit_id);

-- Reversal-never-delete field expense ledger for service visits
CREATE TABLE IF NOT EXISTS site_visit_expenses (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    visit_id        UUID NOT NULL REFERENCES site_visits(id) ON DELETE CASCADE,
    category        VARCHAR(24) NOT NULL DEFAULT 'CONVEYANCE'
                    CHECK (category IN ('CONVEYANCE', 'FOOD', 'ACCOMMODATION', 'TOOLS', 'LOCAL_BUY', 'OTHER')),
    amount          NUMERIC(12,2) NOT NULL CHECK (amount > 0),
    description     TEXT NOT NULL DEFAULT '',
    receipt_key     TEXT NOT NULL DEFAULT '',
    status          VARCHAR(24) NOT NULL DEFAULT 'SUBMITTED'
                    CHECK (status IN ('SUBMITTED', 'APPROVED', 'REVERSED')),
    submitted_by    TEXT NOT NULL DEFAULT '',
    approved_by     TEXT NOT NULL DEFAULT '',
    reversed_by_id  TEXT NOT NULL DEFAULT '',
    reversed_reason TEXT NOT NULL DEFAULT '',
    reversed_at     TIMESTAMPTZ NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_site_visit_expenses_visit ON site_visit_expenses (visit_id);
