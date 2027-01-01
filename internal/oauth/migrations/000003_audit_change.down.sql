SET LOCAL lock_timeout = '3s';

ALTER TABLE mcp_audit
    DROP COLUMN entity_type,
    DROP COLUMN entity_id,
    DROP COLUMN change_id;
