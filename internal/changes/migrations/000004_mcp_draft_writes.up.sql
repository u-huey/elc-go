SET LOCAL lock_timeout = '3s';

CREATE TABLE mcp_draft_writes (
    actor uuid NOT NULL,
    at    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX mcp_draft_writes_actor_at_idx ON mcp_draft_writes (actor, at);
