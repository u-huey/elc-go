SET LOCAL lock_timeout = '3s';

DROP TRIGGER IF EXISTS trg_redirect_one_target ON redirects;
DROP FUNCTION IF EXISTS elc_redirect_one_target();
DROP INDEX IF EXISTS idx_redirects_route_key;
DROP FUNCTION IF EXISTS elc_route_target_key(TEXT);
DROP FUNCTION IF EXISTS elc_route_key(TEXT);
