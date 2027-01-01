package infrastructure

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/u-huey/elc-go/internal/oauth/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
)

type Repository struct {
	q db.Querier
}

var _ domain.Repository = (*Repository)(nil)

func NewRepository(q db.Querier) *Repository {
	return &Repository{q: q}
}

func (r *Repository) CreateGrant(ctx context.Context, grant domain.Grant) (string, error) {
	var id string
	err := r.q.QueryRow(ctx, `
		WITH staff AS (
			SELECT id FROM users
			WHERE id = $2 AND status = 'active' AND role IN ('user', 'admin', 'super_admin')
			FOR SHARE
		)
		INSERT INTO mcp_grants (client_id, user_id, redirect_host, scopes)
		SELECT $1, staff.id, $3, $4 FROM staff
		RETURNING id`,
		grant.ClientID, grant.UserID, grant.RedirectHost, grant.Scopes).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", apperr.NewForbiddenError("account may not connect")
	}
	if err != nil {
		return "", fmt.Errorf("oauth create grant: %w", err)
	}
	return id, nil
}

func (r *Repository) RevokeGrant(ctx context.Context, id string, reason domain.RevokeReason) error {
	_, err := r.q.Exec(ctx,
		"UPDATE mcp_grants SET revoked_at = now(), revoke_reason = $2 WHERE id = $1 AND revoked_at IS NULL",
		id, reason)
	if err != nil {
		return fmt.Errorf("oauth revoke grant: %w", err)
	}
	return nil
}

func (r *Repository) AddToken(ctx context.Context, token domain.Token) error {
	_, err := r.q.Exec(ctx,
		"INSERT INTO mcp_tokens (token_hash, grant_id, kind, expires_at) VALUES ($1, $2, $3, now() + $4::interval)",
		token.Hash, token.GrantID, token.Kind, token.TTL)
	if err != nil {
		return fmt.Errorf("oauth add token: %w", err)
	}
	return nil
}

func (r *Repository) IdentityByAccessToken(ctx context.Context, tokenHash string) (*domain.Identity, error) {
	var i domain.Identity
	err := r.q.QueryRow(ctx, `
		WITH found AS (
			SELECT u.id AS user_id, u.role::text AS role, COALESCE(u.name, '') AS name,
				g.id AS grant_id, g.client_id, g.scopes
			FROM mcp_tokens t
			JOIN mcp_grants g ON g.id = t.grant_id
			JOIN users u ON u.id = g.user_id
			WHERE t.token_hash = $1 AND t.kind = 'access' AND t.expires_at > now()
				AND g.revoked_at IS NULL
				AND u.status = 'active' AND u.role IN ('user', 'admin', 'super_admin')
		), touched AS (
			UPDATE mcp_grants SET last_used_at = now()
			WHERE id = (SELECT grant_id FROM found)
				AND (last_used_at IS NULL OR last_used_at < now() - interval '1 minute')
		)
		SELECT user_id, role, name, grant_id, client_id, scopes FROM found`, tokenHash).
		Scan(&i.UserID, &i.Role, &i.Name, &i.GrantID, &i.ClientID, &i.Scopes)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("oauth identity by access token: %w", err)
	}
	return &i, nil
}

func (r *Repository) AddAudit(ctx context.Context, entry domain.AuditEntry) error {
	_, err := r.q.Exec(ctx, `
		INSERT INTO mcp_audit (user_id, grant_id, action, outcome, duration_ms, entity_type, entity_id, change_id)
		VALUES (NULLIF($1, '')::uuid, NULLIF($2, '')::uuid, $3, $4, $5,
			NULLIF($6, ''), NULLIF($7, '')::uuid, NULLIF($8, '')::uuid)`,
		entry.UserID, entry.GrantID, entry.Action, entry.Outcome, entry.Duration.Milliseconds(),
		entry.EntityType, entry.EntityID, entry.ChangeID)
	if err != nil {
		return fmt.Errorf("oauth add audit: %w", err)
	}
	return nil
}
