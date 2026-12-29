ALTER TABLE services ADD COLUMN topic_labels text[] NOT NULL DEFAULT '{}';
