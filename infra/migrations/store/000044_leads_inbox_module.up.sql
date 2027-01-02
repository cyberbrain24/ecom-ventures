-- 000044_leads_inbox_module.up.sql
-- Universal Leads CRM, Unified Omnichannel Inbox, Saved Replies & AI Handoff Settings
-- Strictly tenant-isolated inside each store's dedicated database.

CREATE TABLE IF NOT EXISTS leads (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    lead_code           VARCHAR(32) NOT NULL UNIQUE,
    mode                VARCHAR(16) NOT NULL DEFAULT 'B2B' CHECK (mode IN ('RETAIL', 'B2B')),
    company_name        VARCHAR(200) NOT NULL DEFAULT '',
    contact_name        VARCHAR(160) NOT NULL,
    phone               VARCHAR(40) NOT NULL DEFAULT '',
    phone_normalized    VARCHAR(32) NOT NULL DEFAULT '',
    email               VARCHAR(255) NOT NULL DEFAULT '',
    address             TEXT NOT NULL DEFAULT '',
    area                VARCHAR(120) NOT NULL DEFAULT '',
    industry            VARCHAR(120) NOT NULL DEFAULT '',
    service_needed      VARCHAR(200) NOT NULL DEFAULT '',
    job_size            VARCHAR(120) NOT NULL DEFAULT '',
    timeline            VARCHAR(120) NOT NULL DEFAULT '',
    estimated_value     NUMERIC(14, 2) NOT NULL DEFAULT 0.00,
    source              VARCHAR(32) NOT NULL DEFAULT 'WEBSITE_FORM'
                        CHECK (source IN (
                            'WEBSITE_FORM', 'MESSENGER', 'INSTAGRAM', 'WHATSAPP',
                            'EMAIL', 'LINKEDIN_MANUAL', 'META_LEAD_ADS', 'CSV_IMPORT',
                            'MANUAL', 'ABANDONED_CHECKOUT'
                        )),
    status              VARCHAR(24) NOT NULL DEFAULT 'NEW'
                        CHECK (status IN (
                            'NEW', 'CONTACTED', 'INTERESTED', 'SITE_VISIT',
                            'QUOTATION_SENT', 'NEGOTIATION', 'WON', 'LOST'
                        )),
    assigned_to_id      TEXT NOT NULL DEFAULT '',
    assigned_to_email   TEXT NOT NULL DEFAULT '',
    notes               TEXT NOT NULL DEFAULT '',
    next_followup_at    TIMESTAMPTZ,
    followup_step       INTEGER NOT NULL DEFAULT 0,
    followup_paused     BOOLEAN NOT NULL DEFAULT FALSE,
    ai_enabled          BOOLEAN NOT NULL DEFAULT TRUE,
    ai_handoff_reason   VARCHAR(255) NOT NULL DEFAULT '',
    unread_count        INTEGER NOT NULL DEFAULT 0,
    last_message_at     TIMESTAMPTZ,
    last_message_preview VARCHAR(255) NOT NULL DEFAULT '',
    converted_order_id  UUID,
    converted_project_id UUID,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_leads_status_created ON leads (status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_leads_source ON leads (source);
CREATE INDEX IF NOT EXISTS idx_leads_phone_norm ON leads (phone_normalized) WHERE phone_normalized <> '';
CREATE INDEX IF NOT EXISTS idx_leads_email_lower ON leads (LOWER(email)) WHERE email <> '';
CREATE INDEX IF NOT EXISTS idx_leads_assigned_email ON leads (assigned_to_email) WHERE assigned_to_email <> '';
CREATE INDEX IF NOT EXISTS idx_leads_followup ON leads (next_followup_at) WHERE next_followup_at IS NOT NULL AND status NOT IN ('WON', 'LOST');
CREATE INDEX IF NOT EXISTS idx_leads_last_message ON leads (last_message_at DESC NULLS LAST);

CREATE TABLE IF NOT EXISTS lead_messages (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    lead_id             UUID NOT NULL REFERENCES leads(id) ON DELETE CASCADE,
    channel             VARCHAR(32) NOT NULL DEFAULT 'WEBSITE_FORM'
                        CHECK (channel IN (
                            'WEBSITE_FORM', 'EMAIL', 'MESSENGER', 'INSTAGRAM',
                            'WHATSAPP', 'LINKEDIN_MANUAL', 'INTERNAL_NOTE'
                        )),
    direction           VARCHAR(16) NOT NULL
                        CHECK (direction IN ('INBOUND', 'OUTBOUND', 'INTERNAL')),
    sender_type         VARCHAR(16) NOT NULL
                        CHECK (sender_type IN ('CUSTOMER', 'AI', 'STAFF', 'SYSTEM')),
    sender_name         VARCHAR(160) NOT NULL DEFAULT '',
    body                TEXT NOT NULL,
    attachments         JSONB NOT NULL DEFAULT '[]'::jsonb,
    external_message_id VARCHAR(255) NOT NULL DEFAULT '',
    is_read             BOOLEAN NOT NULL DEFAULT FALSE,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_lead_messages_lead_created ON lead_messages (lead_id, created_at ASC);
CREATE INDEX IF NOT EXISTS idx_lead_messages_unread ON lead_messages (lead_id, is_read) WHERE is_read = FALSE;

CREATE TABLE IF NOT EXISTS lead_saved_replies (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title       VARCHAR(120) NOT NULL,
    shortcut    VARCHAR(40) NOT NULL DEFAULT '',
    body        TEXT NOT NULL,
    language    VARCHAR(16) NOT NULL DEFAULT 'BN_EN',
    category    VARCHAR(60) NOT NULL DEFAULT 'GENERAL',
    is_active   BOOLEAN NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS lead_automation_settings (
    id                       INTEGER PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    store_mode               VARCHAR(16) NOT NULL DEFAULT 'B2B' CHECK (store_mode IN ('RETAIL', 'B2B')),
    ai_enabled               BOOLEAN NOT NULL DEFAULT TRUE,
    ai_brand_voice           TEXT NOT NULL DEFAULT 'Helpful, polite, and concise. Reply in Bangla or English matching the customer. Never invent prices, discounts, stock, or delivery guarantees.',
    ai_services_summary      TEXT NOT NULL DEFAULT '',
    ai_handoff_keywords      JSONB NOT NULL DEFAULT '["human", "agent", "person", "discount", "final price", "complaint", "refund", "tender", "urgent", "মানুষ", "ডিসকাউন্ট", "দাম", "অভিযোগ"]'::jsonb,
    followup_days            JSONB NOT NULL DEFAULT '[2, 5, 10]'::jsonb,
    auto_assign_default_email TEXT NOT NULL DEFAULT '',
    daily_email_limit        INTEGER NOT NULL DEFAULT 50,
    updated_at               TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO lead_automation_settings (id) VALUES (1) ON CONFLICT (id) DO NOTHING;
