SET LOCAL lock_timeout = '3s';

ALTER TABLE content_change_events DROP COLUMN via;
ALTER TABLE content_changes DROP COLUMN via;
