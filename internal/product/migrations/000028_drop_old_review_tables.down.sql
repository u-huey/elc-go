CREATE TABLE product_rejections (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id  uuid NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    revision_id uuid,
    reason      text NOT NULL,
    rejected_by uuid,
    rejected_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX product_rejections_product_idx ON product_rejections (product_id, rejected_at DESC);

CREATE TYPE product_revision_status AS ENUM ('pending', 'rejected', 'applied', 'discarded');

CREATE TABLE product_revisions (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id  uuid NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    payload     jsonb NOT NULL,
    status      product_revision_status NOT NULL DEFAULT 'pending',
    version     integer NOT NULL DEFAULT 1,
    created_by  uuid,
    created_at  timestamptz NOT NULL DEFAULT now(),
    decided_by  uuid,
    decided_at  timestamptz
);

CREATE UNIQUE INDEX product_revisions_one_open
    ON product_revisions (product_id)
    WHERE status IN ('pending', 'rejected');

ALTER TABLE product_rejections
    ADD CONSTRAINT product_rejections_revision_fk
    FOREIGN KEY (revision_id) REFERENCES product_revisions(id) ON DELETE CASCADE;
