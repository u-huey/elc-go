SET LOCAL lock_timeout = '3s';

ALTER TABLE mcp_audit
    ADD COLUMN entity_type text,
    ADD COLUMN entity_id   uuid,
    ADD COLUMN change_id   uuid;
