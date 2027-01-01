package infrastructure

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/u-huey/elc-go/internal/oauth/domain"
)

var _ domain.TokenRepository = (*Repository)(nil)

func (r *Repository) InTx(ctx context.Context, fn func(domain.TokenRepository) error) error {
	tx, err := r.q.Begin(ctx)
	if err != nil {
		return fmt.Errorf("oauth begin: %w", err)
	}
	defer tx.Rollback(context.WithoutCancel(ctx))
	if err := fn(NewRepository(tx)); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("oauth commit: %w", err)
	}
	return nil
}

func (r *Repository) LockCode(ctx context.Context, codeHash string) (*domain.IssuedCode, error) {
	if _, err := r.q.Exec(ctx, `SELECT 1 FROM users
		WHERE id = (SELECT user_id FROM mcp_auth_requests WHERE code_hash = $1) FOR SHARE`, codeHash); err != nil {
		return nil, fmt.Errorf("oauth lock account of code: %w", err)
	}
	var c domain.IssuedCode
	err := r.q.QueryRow(ctx, `
		SELECT client_id, redirect_uri, scopes, code_challenge, user_id, COALESCE(grant_id::text, ''),
			code_used_at IS NOT NULL, code_expires_at <= now()
		FROM mcp_auth_requests WHERE code_hash = $1 FOR UPDATE`, codeHash).
		Scan(&c.Request.ClientID, &c.Request.RedirectURI, &c.Request.Scopes, &c.Request.CodeChallenge,
			&c.UserID, &c.GrantID, &c.Used, &c.Expired)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("oauth lock code: %w", err)
	}
	return &c, nil
}

func (r *Repository) UseCode(ctx context.Context, codeHash, grantID string) error {
	return r.useOnce(ctx, `
		WITH used AS (
			UPDATE mcp_auth_requests SET code_used_at = now(), grant_id = $2
			WHERE code_hash = $1 AND code_used_at IS NULL RETURNING client_id
		)
		UPDATE mcp_clients SET last_used_at = now() WHERE client_id = (SELECT client_id FROM used)`, codeHash, grantID)
}

func (r *Repository) LockRefreshToken(ctx context.Context, tokenHash string) (*domain.IssuedRefresh, error) {
	var t domain.IssuedRefresh
	err := r.q.QueryRow(ctx, `
		SELECT g.id, g.client_id, g.scopes, t.used_at IS NOT NULL,
			t.expires_at > now() AND g.revoked_at IS NULL
				AND u.status = 'active' AND u.role IN ('user', 'admin', 'super_admin')
		FROM mcp_tokens t JOIN mcp_grants g ON g.id = t.grant_id JOIN users u ON u.id = g.user_id
		WHERE t.token_hash = $1 AND t.kind = 'refresh' FOR UPDATE OF t`, tokenHash).
		Scan(&t.GrantID, &t.ClientID, &t.Scopes, &t.Used, &t.Live)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("oauth lock refresh token: %w", err)
	}
	return &t, nil
}

func (r *Repository) UseRefreshToken(ctx context.Context, tokenHash string) error {
	return r.useOnce(ctx, "UPDATE mcp_tokens SET used_at = now() WHERE token_hash = $1 AND used_at IS NULL", tokenHash)
}

func (r *Repository) useOnce(ctx context.Context, update string, args ...any) error {
	tag, err := r.q.Exec(ctx, update, args...)
	if err != nil {
		return fmt.Errorf("oauth use once: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return domain.InvalidGrant()
	}
	return nil
}
