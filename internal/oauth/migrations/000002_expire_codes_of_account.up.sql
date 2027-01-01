SET LOCAL lock_timeout = '3s';

CREATE OR REPLACE FUNCTION mcp_revoke_grants_of_account() RETURNS trigger AS $$
BEGIN
    UPDATE mcp_grants SET revoked_at = now(), revoke_reason = 'account'
    WHERE user_id = NEW.id AND revoked_at IS NULL;
    UPDATE mcp_auth_requests SET code_expires_at = now()
    WHERE user_id = NEW.id AND code_used_at IS NULL AND code_expires_at > now();
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
