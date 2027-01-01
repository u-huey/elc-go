SET LOCAL lock_timeout = '3s';

ALTER TABLE contacts ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now();
