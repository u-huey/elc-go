SET LOCAL lock_timeout = '3s';

ALTER TABLE redirect_drafts
    ADD COLUMN via text NOT NULL DEFAULT 'admin' CONSTRAINT redirect_drafts_via_check CHECK (via IN ('admin', 'mcp'));
