CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE IF NOT EXISTS services (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    title TEXT NOT NULL,
    slug TEXT NOT NULL UNIQUE,
    group_id UUID, -- was a FK to service_groups; both are gone (see 000009)
    category_id UUID REFERENCES categories(id) ON DELETE SET NULL,
    original_price BIGINT,
    sale_price BIGINT,
    discount_percent INTEGER,
    price_display_text TEXT,
    labels TEXT[],
    description TEXT,
    content JSONB,
    image TEXT,
    meta_title TEXT,
    meta_description TEXT,
    is_featured BOOLEAN DEFAULT false,
    is_published BOOLEAN DEFAULT true,
    order_index INTEGER DEFAULT 0,
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now(),
    deleted_at TIMESTAMPTZ
);
