-- 000034_product_fts_search.up.sql
-- Adds weighted PostgreSQL Full-Text Search (tsvector + GIN) and trigram typo tolerance
-- without adding an external Meilisearch container to the shared 12GB VPS.

CREATE EXTENSION IF NOT EXISTS pg_trgm;

ALTER TABLE products
    ADD COLUMN IF NOT EXISTS search_vector TSVECTOR
    GENERATED ALWAYS AS (
        setweight(to_tsvector('simple', coalesce(title, '')), 'A') ||
        setweight(to_tsvector('simple', coalesce(sku, '')), 'A') ||
        setweight(to_tsvector('simple', coalesce(slug, '')), 'B') ||
        setweight(to_tsvector('simple', coalesce(summary, '')), 'C')
    ) STORED;

CREATE INDEX IF NOT EXISTS idx_products_search_vector
    ON products USING GIN (search_vector);

CREATE INDEX IF NOT EXISTS idx_products_title_trgm
    ON products USING GIN (title gin_trgm_ops);
