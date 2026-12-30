-- 000043_product_video_urls.up.sql
-- Multi-video support per product (ordered JSONB array), keeping legacy video_url in sync.

ALTER TABLE products
    ADD COLUMN IF NOT EXISTS video_urls JSONB NOT NULL DEFAULT '[]'::jsonb;

-- Backfill existing single video_url entries into video_urls idempotently
UPDATE products
SET video_urls = jsonb_build_array(btrim(video_url))
WHERE COALESCE(btrim(video_url), '') <> ''
  AND (video_urls IS NULL OR jsonb_array_length(video_urls) = 0);
