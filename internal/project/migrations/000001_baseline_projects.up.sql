CREATE EXTENSION IF NOT EXISTS "pgcrypto";

DO $$ BEGIN
    CREATE TYPE product_condition AS ENUM ('new', 'used');
EXCEPTION
    WHEN duplicate_object THEN NULL;
END $$;

CREATE TABLE IF NOT EXISTS projects (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    category_id UUID NOT NULL,
    title TEXT NOT NULL,
    description JSONB NOT NULL DEFAULT '{}'::jsonb,
    images TEXT[] NOT NULL DEFAULT '{}'::text[],
    is_published BOOLEAN DEFAULT true,
    order_index INTEGER DEFAULT 0,
    created_at TIMESTAMPTZ DEFAULT now(),
    slug TEXT NOT NULL UNIQUE,
    updated_at TIMESTAMPTZ DEFAULT now(),
    is_featured BOOLEAN DEFAULT false,
    deleted_at TIMESTAMPTZ,
    meta_title TEXT,
    meta_description TEXT,
    project_type_id UUID REFERENCES project_type(id) ON DELETE SET NULL
);

CREATE TABLE IF NOT EXISTS project_category (
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    category_id UUID NOT NULL REFERENCES categories(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT timezone('utc'::text, now()),
    condition product_condition NOT NULL DEFAULT 'new'::product_condition,
    PRIMARY KEY (project_id, category_id, condition)
);

CREATE INDEX IF NOT EXISTS idx_project_category_category_id ON project_category (category_id);
CREATE INDEX IF NOT EXISTS idx_project_category_project_id ON project_category (project_id);

CREATE TABLE IF NOT EXISTS project_service (
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    service_id UUID NOT NULL REFERENCES services(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT timezone('utc'::text, now()),
    PRIMARY KEY (project_id, service_id)
);
