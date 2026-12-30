-- 000041_multi_location_inventory.up.sql
-- Additive multi-location inventory: warehouses, showrooms, branches, project site stock,
-- engineer vans, and RMA bins. Keeps variant_inventory totals in sync.

CREATE TABLE IF NOT EXISTS inventory_locations (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code          VARCHAR(32) NOT NULL UNIQUE,
    name          VARCHAR(150) NOT NULL,
    location_type VARCHAR(24) NOT NULL DEFAULT 'WAREHOUSE'
                  CHECK (location_type IN ('WAREHOUSE', 'SHOWROOM', 'BRANCH', 'SITE', 'VEHICLE', 'RMA', 'OTHER')),
    address       TEXT NOT NULL DEFAULT '',
    phone         VARCHAR(40) NOT NULL DEFAULT '',
    is_default    BOOLEAN NOT NULL DEFAULT FALSE,
    is_active     BOOLEAN NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_inventory_locations_active ON inventory_locations (is_active, is_default DESC, name ASC);

CREATE TABLE IF NOT EXISTS variant_location_inventory (
    location_id        UUID NOT NULL REFERENCES inventory_locations(id) ON DELETE CASCADE,
    variant_id         UUID NOT NULL REFERENCES product_variants(id) ON DELETE CASCADE,
    quantity_available INTEGER NOT NULL DEFAULT 0 CHECK (quantity_available >= 0),
    quantity_reserved  INTEGER NOT NULL DEFAULT 0 CHECK (quantity_reserved >= 0),
    bin_code           VARCHAR(64) NOT NULL DEFAULT '',
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (location_id, variant_id)
);

CREATE INDEX IF NOT EXISTS idx_variant_location_inv_variant ON variant_location_inventory (variant_id);

CREATE TABLE IF NOT EXISTS inventory_transfers (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transfer_number  VARCHAR(32) NOT NULL UNIQUE,
    from_location_id UUID NOT NULL REFERENCES inventory_locations(id) ON DELETE RESTRICT,
    to_location_id   UUID NOT NULL REFERENCES inventory_locations(id) ON DELETE RESTRICT,
    variant_id       UUID NOT NULL REFERENCES product_variants(id) ON DELETE RESTRICT,
    qty              INTEGER NOT NULL CHECK (qty > 0),
    notes            TEXT NOT NULL DEFAULT '',
    performed_by     TEXT NOT NULL DEFAULT '',
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (from_location_id <> to_location_id)
);

CREATE INDEX IF NOT EXISTS idx_inventory_transfers_created ON inventory_transfers (created_at DESC);

-- Seed default Main Warehouse idempotently
INSERT INTO inventory_locations (code, name, location_type, is_default, is_active)
VALUES ('WH-MAIN', 'Main Warehouse', 'WAREHOUSE', TRUE, TRUE)
ON CONFLICT (code) DO NOTHING;

-- Backfill existing variant_inventory balances into the default location idempotently
INSERT INTO variant_location_inventory (location_id, variant_id, quantity_available, quantity_reserved, updated_at)
SELECT
    (SELECT id FROM inventory_locations WHERE is_default = TRUE ORDER BY created_at ASC LIMIT 1),
    vi.variant_id,
    vi.quantity_available,
    vi.quantity_reserved,
    NOW()
FROM variant_inventory vi
ON CONFLICT (location_id, variant_id) DO NOTHING;
