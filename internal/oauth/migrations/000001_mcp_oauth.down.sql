DROP TRIGGER IF EXISTS trg_mcp_revoke_grants ON users;
DROP FUNCTION IF EXISTS mcp_revoke_grants_of_account();
DROP TABLE IF EXISTS mcp_audit;
DROP TABLE IF EXISTS mcp_tokens;
DROP TABLE IF EXISTS mcp_auth_requests;
DROP TABLE IF EXISTS mcp_grants;
DROP TABLE IF EXISTS mcp_clients;
