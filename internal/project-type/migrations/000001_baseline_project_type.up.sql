CREATE TABLE IF NOT EXISTS project_type (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT timezone('utc'::text, now()),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT timezone('utc'::text, now()),
    deleted_at TIMESTAMPTZ,
    slug TEXT NOT NULL UNIQUE,
    image TEXT,
    meta_title TEXT,
    meta_description TEXT,
    is_featured BOOLEAN DEFAULT false,
    order_index INTEGER DEFAULT 0
);

CREATE TABLE IF NOT EXISTS project_type_category (
    project_type_id UUID NOT NULL REFERENCES project_type(id) ON DELETE CASCADE,
    category_id UUID NOT NULL REFERENCES categories(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT timezone('utc'::text, now()),
    PRIMARY KEY (project_type_id, category_id)
);

CREATE INDEX IF NOT EXISTS idx_service_type_category_category_id ON project_type_category (category_id);
CREATE INDEX IF NOT EXISTS idx_service_type_category_service_type_id ON project_type_category (project_type_id);
