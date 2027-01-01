SET LOCAL lock_timeout = '3s';

CREATE TABLE mcp_clients (
    client_id     text PRIMARY KEY,
    source        text NOT NULL CHECK (source IN ('dcr', 'cimd')),
    name          text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 200),
    redirect_uris text[] NOT NULL CHECK (cardinality(redirect_uris) > 0),
    created_at    timestamptz NOT NULL DEFAULT now(),
    last_used_at  timestamptz
);
CREATE INDEX mcp_clients_unused_idx ON mcp_clients (created_at) WHERE last_used_at IS NULL;

CREATE TABLE mcp_grants (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    client_id     text NOT NULL REFERENCES mcp_clients(client_id),
    user_id       uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    redirect_host text NOT NULL,
    scopes        text[] NOT NULL CHECK (cardinality(scopes) > 0),
    created_at    timestamptz NOT NULL DEFAULT now(),
    last_used_at  timestamptz,
    revoked_at    timestamptz,
    revoke_reason text CHECK (revoke_reason IN ('disconnected', 'code_reused', 'refresh_reused', 'account')),
    CONSTRAINT mcp_grants_revoke_reason_given CHECK ((revoked_at IS NULL) = (revoke_reason IS NULL))
);
CREATE INDEX mcp_grants_live_user_idx ON mcp_grants (user_id) WHERE revoked_at IS NULL;

CREATE TABLE mcp_auth_requests (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    client_id       text NOT NULL REFERENCES mcp_clients(client_id) ON DELETE CASCADE,
    redirect_uri    text NOT NULL,
    state           text NOT NULL DEFAULT '',
    scopes          text[] NOT NULL CHECK (cardinality(scopes) > 0),
    code_challenge  text NOT NULL CHECK (code_challenge ~ '^[A-Za-z0-9_-]{43}$'),
    created_at      timestamptz NOT NULL DEFAULT now(),
    expires_at      timestamptz NOT NULL,
    user_id         uuid REFERENCES users(id) ON DELETE CASCADE,
    decided_at      timestamptz,
    code_hash       text UNIQUE CHECK (code_hash ~ '^[0-9a-f]{64}$'),
    code_expires_at timestamptz,
    code_used_at    timestamptz,
    grant_id        uuid REFERENCES mcp_grants(id) ON DELETE CASCADE,
    CONSTRAINT mcp_auth_requests_decided_by CHECK ((decided_at IS NULL) = (user_id IS NULL)),
    CONSTRAINT mcp_auth_requests_code_decided CHECK (code_hash IS NULL OR decided_at IS NOT NULL),
    CONSTRAINT mcp_auth_requests_code_expires CHECK ((code_hash IS NULL) = (code_expires_at IS NULL)),
    CONSTRAINT mcp_auth_requests_used_code CHECK (code_used_at IS NULL OR code_hash IS NOT NULL),
    CONSTRAINT mcp_auth_requests_used_grant CHECK ((code_used_at IS NULL) = (grant_id IS NULL))
);

CREATE TABLE mcp_tokens (
    token_hash text PRIMARY KEY CHECK (token_hash ~ '^[0-9a-f]{64}$'),
    grant_id   uuid NOT NULL REFERENCES mcp_grants(id) ON DELETE CASCADE,
    kind       text NOT NULL CHECK (kind IN ('access', 'refresh')),
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    used_at    timestamptz
);
CREATE INDEX mcp_tokens_grant_idx ON mcp_tokens (grant_id);

CREATE TABLE mcp_audit (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    at          timestamptz NOT NULL DEFAULT now(),
    user_id     uuid REFERENCES users(id) ON DELETE SET NULL,
    grant_id    uuid REFERENCES mcp_grants(id) ON DELETE SET NULL,
    action      text NOT NULL CHECK (char_length(action) BETWEEN 1 AND 100),
    outcome     text NOT NULL CHECK (char_length(outcome) BETWEEN 1 AND 100),
    duration_ms integer NOT NULL
);
CREATE INDEX mcp_audit_at_idx ON mcp_audit (at);

CREATE FUNCTION mcp_revoke_grants_of_account() RETURNS trigger AS $$
BEGIN
    UPDATE mcp_grants SET revoked_at = now(), revoke_reason = 'account'
    WHERE user_id = NEW.id AND revoked_at IS NULL;
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_mcp_revoke_grants
    AFTER UPDATE OF status, role ON users
    FOR EACH ROW
    WHEN (NEW.status <> 'active' OR NEW.role NOT IN ('user', 'admin', 'super_admin'))
    EXECUTE FUNCTION mcp_revoke_grants_of_account();
