BEGIN;

DROP TRIGGER IF EXISTS trg_sync_service_type_slug ON project_type;
DROP FUNCTION IF EXISTS sync_service_type_slug_registry();

COMMIT;
