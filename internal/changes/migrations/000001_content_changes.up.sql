CREATE TABLE IF NOT EXISTS content_changes (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    entity_type  text NOT NULL,
    entity_id    uuid NOT NULL,
    action       text NOT NULL CHECK (action IN ('create', 'update', 'delete', 'restore')),
    title        text NOT NULL DEFAULT '',
    payload      jsonb,
    before       jsonb,
    status       text NOT NULL CHECK (status IN ('pending', 'rejected', 'applied', 'withdrawn')),
    version      integer NOT NULL,
    authors      uuid[] NOT NULL CHECK (cardinality(authors) > 0),
    requested_by uuid NOT NULL REFERENCES users(id),
    decided_by   uuid REFERENCES users(id),
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT content_changes_author_requested CHECK (requested_by = ANY(authors)),
    CONSTRAINT content_changes_no_self_approval CHECK (decided_by IS NULL OR NOT (decided_by = ANY(authors))),
    CONSTRAINT content_changes_decided CHECK (status NOT IN ('applied', 'rejected') OR decided_by IS NOT NULL)
);

CREATE UNIQUE INDEX IF NOT EXISTS content_changes_one_open
    ON content_changes (entity_type, entity_id) WHERE status IN ('pending', 'rejected');
CREATE INDEX IF NOT EXISTS content_changes_status_idx ON content_changes (status, updated_at DESC);

CREATE TABLE IF NOT EXISTS content_change_events (
    id        bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    change_id uuid NOT NULL REFERENCES content_changes(id) ON DELETE CASCADE,
    event     text NOT NULL CHECK (event IN ('submitted', 'edited', 'rejected', 'applied', 'withdrawn')),
    actor     uuid NOT NULL REFERENCES users(id),
    reason    text,
    at        timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS content_change_events_change_idx ON content_change_events (change_id, id);
