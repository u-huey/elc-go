SET LOCAL lock_timeout = '3s';

ALTER TABLE contacts DROP COLUMN updated_at;
