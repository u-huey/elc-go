SET LOCAL lock_timeout = '3s';

ALTER TABLE content_changes
    ADD COLUMN via text NOT NULL DEFAULT 'admin' CONSTRAINT content_changes_via_check CHECK (via IN ('admin', 'mcp'));
ALTER TABLE content_change_events
    ADD COLUMN via text NOT NULL DEFAULT 'admin' CONSTRAINT content_change_events_via_check CHECK (via IN ('admin', 'mcp'));
