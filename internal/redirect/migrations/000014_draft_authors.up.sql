ALTER TABLE redirect_drafts ADD COLUMN IF NOT EXISTS authors TEXT[] NOT NULL DEFAULT '{}';
UPDATE redirect_drafts SET authors = ARRAY[drafted_by] WHERE authors = '{}';
