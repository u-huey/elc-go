ALTER TABLE projects ADD COLUMN topic_labels text[] NOT NULL DEFAULT '{}';
