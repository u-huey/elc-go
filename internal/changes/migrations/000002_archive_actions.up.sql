ALTER TABLE content_changes DROP CONSTRAINT IF EXISTS content_changes_action_check;
ALTER TABLE content_changes ADD CONSTRAINT content_changes_action_check
    CHECK (action IN ('create', 'update', 'delete', 'restore', 'archive', 'unarchive'));
