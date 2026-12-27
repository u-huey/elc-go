ALTER TABLE services ADD COLUMN IF NOT EXISTS short_title TEXT CHECK (char_length(short_title) <= 40);
