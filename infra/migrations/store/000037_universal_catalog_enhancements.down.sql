-- 000037_universal_catalog_enhancements.down.sql
ALTER TABLE store_settings
    DROP COLUMN IF EXISTS vat_inclusive,
    DROP COLUMN IF EXISTS price_approval_threshold_pct;

DROP TABLE IF EXISTS product_price_history;

ALTER TABLE product_variants DROP CONSTRAINT IF EXISTS chk_variants_low_stock_threshold;
ALTER TABLE product_variants DROP CONSTRAINT IF EXISTS chk_variants_offer_price;
ALTER TABLE product_variants
    DROP COLUMN IF EXISTS low_stock_threshold,
    DROP COLUMN IF EXISTS stock_out_override,
    DROP COLUMN IF EXISTS tier_prices,
    DROP COLUMN IF EXISTS offer_ends_at,
    DROP COLUMN IF EXISTS offer_starts_at,
    DROP COLUMN IF EXISTS offer_price;

ALTER TABLE products DROP CONSTRAINT IF EXISTS chk_products_billing_unit;
ALTER TABLE products DROP CONSTRAINT IF EXISTS chk_products_vat_rate;
ALTER TABLE products DROP CONSTRAINT IF EXISTS chk_products_warranty_type;
ALTER TABLE products DROP CONSTRAINT IF EXISTS chk_products_warranty_months;
DROP INDEX IF EXISTS idx_products_product_code_unique;
ALTER TABLE products
    DROP COLUMN IF EXISTS billing_unit,
    DROP COLUMN IF EXISTS country_of_origin,
    DROP COLUMN IF EXISTS hs_code,
    DROP COLUMN IF EXISTS mpn,
    DROP COLUMN IF EXISTS vat_rate,
    DROP COLUMN IF EXISTS warranty_type,
    DROP COLUMN IF EXISTS warranty_months,
    DROP COLUMN IF EXISTS key_features,
    DROP COLUMN IF EXISTS call_for_price,
    DROP COLUMN IF EXISTS product_code;

ALTER TABLE categories DROP COLUMN IF EXISTS spec_schema;
