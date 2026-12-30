-- 000036_universal_product_types.down.sql
ALTER TABLE store_settings DROP CONSTRAINT IF EXISTS chk_store_settings_vertical;
ALTER TABLE store_settings DROP COLUMN IF EXISTS store_vertical;

DROP TABLE IF EXISTS product_serials;

ALTER TABLE order_items DROP COLUMN IF EXISTS metadata;

DROP INDEX IF EXISTS idx_products_specs_gin;
DROP INDEX IF EXISTS idx_products_product_type;
ALTER TABLE products DROP CONSTRAINT IF EXISTS chk_products_inventory_mode;
ALTER TABLE products DROP CONSTRAINT IF EXISTS chk_products_product_type;
ALTER TABLE products
    DROP COLUMN IF EXISTS fulfillment_config,
    DROP COLUMN IF EXISTS specs,
    DROP COLUMN IF EXISTS requires_shipping,
    DROP COLUMN IF EXISTS inventory_mode,
    DROP COLUMN IF EXISTS product_type;
