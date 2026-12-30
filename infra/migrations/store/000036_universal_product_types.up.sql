-- 000036_universal_product_types.up.sql
-- Extends the catalog & store schema to universally support Physical (Fashion, Decor,
-- Electronics/IT Hardware), Digital, Service (IT/Agency/Consulting), and Hybrid stores
-- with zero breaking changes to existing stores.

-- 1. Universal product capabilities on products
ALTER TABLE products
    ADD COLUMN IF NOT EXISTS product_type VARCHAR(24) NOT NULL DEFAULT 'PHYSICAL',
    ADD COLUMN IF NOT EXISTS inventory_mode VARCHAR(24) NOT NULL DEFAULT 'TRACK_QTY',
    ADD COLUMN IF NOT EXISTS requires_shipping BOOLEAN NOT NULL DEFAULT TRUE,
    ADD COLUMN IF NOT EXISTS specs JSONB NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN IF NOT EXISTS fulfillment_config JSONB NOT NULL DEFAULT '{}'::jsonb;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'chk_products_product_type'
    ) THEN
        ALTER TABLE products
            ADD CONSTRAINT chk_products_product_type
            CHECK (product_type IN ('PHYSICAL', 'DIGITAL', 'SERVICE', 'BUNDLE'));
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'chk_products_inventory_mode'
    ) THEN
        ALTER TABLE products
            ADD CONSTRAINT chk_products_inventory_mode
            CHECK (inventory_mode IN ('TRACK_QTY', 'UNLIMITED', 'SERIAL_TRACKED', 'CAPACITY_SLOT'));
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_products_product_type ON products (product_type);
CREATE INDEX IF NOT EXISTS idx_products_specs_gin ON products USING GIN (specs);

-- 2. Per-order-item structured metadata (service intake briefs, custom decor dimensions, digital delivery refs)
ALTER TABLE order_items
    ADD COLUMN IF NOT EXISTS metadata JSONB NOT NULL DEFAULT '{}'::jsonb;

-- 3. Serial / IMEI & warranty tracking for Electronics, Gadgets, and IT Hardware
CREATE TABLE IF NOT EXISTS product_serials (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    variant_id       UUID NOT NULL REFERENCES product_variants(id) ON DELETE CASCADE,
    serial_number    VARCHAR(128) NOT NULL UNIQUE,
    status           VARCHAR(24) NOT NULL DEFAULT 'AVAILABLE'
                     CHECK (status IN ('AVAILABLE', 'RESERVED', 'SOLD', 'RMA', 'DAMAGED')),
    order_item_id    UUID NULL REFERENCES order_items(id) ON DELETE SET NULL,
    warranty_months  INTEGER NOT NULL DEFAULT 0 CHECK (warranty_months >= 0),
    warranty_ends_at TIMESTAMPTZ NULL,
    notes            TEXT NOT NULL DEFAULT '',
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_product_serials_variant_status ON product_serials (variant_id, status);
CREATE INDEX IF NOT EXISTS idx_product_serials_order_item ON product_serials (order_item_id);

-- 4. Store vertical preset (controls which vertical UI panels are surfaced in Store Admin & Storefront)
ALTER TABLE store_settings
    ADD COLUMN IF NOT EXISTS store_vertical VARCHAR(32) NOT NULL DEFAULT 'UNIVERSAL';

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'chk_store_settings_vertical'
    ) THEN
        ALTER TABLE store_settings
            ADD CONSTRAINT chk_store_settings_vertical
            CHECK (store_vertical IN ('FASHION', 'DECOR', 'ELECTRONICS', 'DIGITAL', 'SERVICES', 'UNIVERSAL'));
    END IF;
END $$;
