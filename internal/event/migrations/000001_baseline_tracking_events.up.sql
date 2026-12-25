CREATE TABLE IF NOT EXISTS tracking_events (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at     TIMESTAMPTZ NOT NULL DEFAULT timezone('utc'::text, now()),
    event_name     TEXT NOT NULL,
    event_category TEXT,
    event_label    TEXT,
    page_path      TEXT,
    session_id     TEXT,
    metadata       JSONB
);

CREATE INDEX IF NOT EXISTS idx_tracking_events_lookup
    ON tracking_events (event_name, event_category, event_label);
CREATE INDEX IF NOT EXISTS idx_tracking_events_created_at ON tracking_events (created_at);
