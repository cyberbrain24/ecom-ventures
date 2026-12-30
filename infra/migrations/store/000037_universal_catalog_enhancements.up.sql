-- 000037_universal_catalog_enhancements.up.sql
-- Backward-compatible Tier 1 enhancements inspired by enterprise IT-retail ERP patterns,
-- safe for Fashion, Decor, Electronics/IT, Digital, Services, and Hybrid stores.

-- 1. Optional category-scoped specification schema
ALTER TABLE categories
    ADD COLUMN IF NOT EXISTS spec_schema JSONB NOT NULL DEFAULT '[]'::jsonb;

-- 2. Optional universal product attributes (all safe defaults; zero breaking changes)
ALTER TABLE products
    ADD COLUMN IF NOT EXISTS product_code VARCHAR(32) NULL,
    ADD COLUMN IF NOT EXISTS call_for_price BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS key_features JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS warranty_months INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS warranty_type VARCHAR(16) NOT NULL DEFAULT 'NONE',
    ADD COLUMN IF NOT EXISTS vat_rate NUMERIC(5,2) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS mpn VARCHAR(100) NULL,
    ADD COLUMN IF NOT EXISTS hs_code VARCHAR(16) NULL,
    ADD COLUMN IF NOT EXISTS country_of_origin VARCHAR(2) NULL,
    ADD COLUMN IF NOT EXISTS billing_unit VARCHAR(24) NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_products_product_code_unique
    ON products (product_code) WHERE product_code IS NOT NULL AND product_code <> '';

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_products_warranty_months') THEN
        ALTER TABLE products ADD CONSTRAINT chk_products_warranty_months CHECK (warranty_months >= 0);
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_products_warranty_type') THEN
        ALTER TABLE products ADD CONSTRAINT chk_products_warranty_type CHECK (warranty_type IN ('NONE', 'BRAND', 'SHOP'));
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_products_vat_rate') THEN
        ALTER TABLE products ADD CONSTRAINT chk_products_vat_rate CHECK (vat_rate >= 0 AND vat_rate <= 100);
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_products_billing_unit') THEN
        ALTER TABLE products ADD CONSTRAINT chk_products_billing_unit
            CHECK (billing_unit IS NULL OR billing_unit IN ('PER_JOB', 'PER_HOUR', 'PER_MONTH', 'PER_YEAR'));
    END IF;
END $$;

-- 3. Dated offer prices, B2B tier prices, stock-out switch & low-stock alert per variant
ALTER TABLE product_variants
    ADD COLUMN IF NOT EXISTS offer_price NUMERIC(12,2) NULL,
    ADD COLUMN IF NOT EXISTS offer_starts_at TIMESTAMPTZ NULL,
    ADD COLUMN IF NOT EXISTS offer_ends_at TIMESTAMPTZ NULL,
    ADD COLUMN IF NOT EXISTS tier_prices JSONB NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN IF NOT EXISTS stock_out_override BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS low_stock_threshold INTEGER NOT NULL DEFAULT 5;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_variants_offer_price') THEN
        ALTER TABLE product_variants ADD CONSTRAINT chk_variants_offer_price
            CHECK (offer_price IS NULL OR offer_price >= 0);
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_variants_low_stock_threshold') THEN
        ALTER TABLE product_variants ADD CONSTRAINT chk_variants_low_stock_threshold
            CHECK (low_stock_threshold >= 0);
    END IF;
END $$;

-- 4. Immutable price change audit & optional approval ledger
CREATE TABLE IF NOT EXISTS product_price_history (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id   UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    variant_id   UUID NOT NULL REFERENCES product_variants(id) ON DELETE CASCADE,
    field_name   VARCHAR(32) NOT NULL CHECK (field_name IN ('PRICE', 'COST_PRICE', 'OFFER_PRICE', 'DEALER_PRICE', 'CORPORATE_PRICE')),
    old_value    NUMERIC(12,2) NULL,
    new_value    NUMERIC(12,2) NOT NULL,
    status       VARCHAR(16) NOT NULL DEFAULT 'APPLIED' CHECK (status IN ('PENDING', 'APPROVED', 'REFUSED', 'APPLIED')),
    requested_by TEXT NOT NULL DEFAULT '',
    decided_by   TEXT NOT NULL DEFAULT '',
    reason       TEXT NOT NULL DEFAULT '',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    decided_at   TIMESTAMPTZ NULL
);

CREATE INDEX IF NOT EXISTS idx_price_history_variant ON product_price_history (variant_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_price_history_status ON product_price_history (status) WHERE status = 'PENDING';

-- 5. Per-store opt-in governance settings (defaults keep solo store workflows fast)
ALTER TABLE store_settings
    ADD COLUMN IF NOT EXISTS price_approval_threshold_pct NUMERIC(5,2) NULL,
    ADD COLUMN IF NOT EXISTS vat_inclusive BOOLEAN NOT NULL DEFAULT TRUE;
