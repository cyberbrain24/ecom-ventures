-- Ecom Ventures: Seed IT Products & Services retail theme (Ryans-style high-density layout)
-- Migration Version: 000009_it_products_services_theme.up.sql

INSERT INTO themes (name, slug, description, version, preview_image_url, config_schema, is_active) VALUES
(
    'IT Products & Services',
    'it-products-services',
    'High-density retail layout inspired by ryans.com for laptops, desktops, components, networking gear, and corporate IT services. Crisp light canvas, corporate navy headers, retail green actions, and orange deal accents.',
    '1.0.0',
    NULL,
    '{"variant":"it-retail","colors":{"primary":"#0f172a","secondary":"#00a651","accent":"#ef4a23","background":"#f2f4f8","surface":"#ffffff","text":"#111827","muted":"#64748b"},"fonts":{"heading":"Inter","body":"Inter"},"radius":"sm","density":"compact","hero":"it-retail-grid"}'::jsonb,
    TRUE
)
ON CONFLICT (slug) DO NOTHING;
