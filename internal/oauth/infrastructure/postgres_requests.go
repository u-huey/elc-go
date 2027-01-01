package infrastructure

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/u-huey/elc-go/internal/oauth/domain"
)

var _ domain.RequestRepository = (*Repository)(nil)

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}$`)

func (r *Repository) IsStaff(ctx context.Context, userID string) (bool, error) {
	var staff bool
	err := r.q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users
		WHERE id = $1 AND status = 'active' AND role IN ('user', 'admin', 'super_admin'))`, userID).Scan(&staff)
	if err != nil {
		return false, fmt.Errorf("oauth is staff: %w", err)
	}
	return staff, nil
}

func (r *Repository) AddRequest(ctx context.Context, request domain.AuthRequest, ttl time.Duration, maxPending int) (string, bool, error) {
	var id string
	err := r.q.QueryRow(ctx, `
		INSERT INTO mcp_auth_requests (client_id, redirect_uri, state, scopes, code_challenge, expires_at)
		SELECT $1, $2, $3, $4, $5, now() + $6::interval
		WHERE (SELECT count(*) FROM mcp_auth_requests WHERE decided_at IS NULL AND expires_at > now()) < $7
		RETURNING id`,
		request.ClientID, request.RedirectURI, request.State, request.Scopes, request.CodeChallenge, ttl, maxPending).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("oauth add request: %w", err)
	}
	return id, true, nil
}

func (r *Repository) PendingRequest(ctx context.Context, id string) (*domain.PendingRequest, error) {
	if !isUUID(id) {
		return nil, nil
	}
	var p domain.PendingRequest
	err := r.q.QueryRow(ctx, `
		SELECT c.name, r.redirect_uri, r.scopes, r.expires_at
		FROM mcp_auth_requests r JOIN mcp_clients c ON c.client_id = r.client_id
		WHERE r.id = $1 AND r.decided_at IS NULL AND r.expires_at > now()`, id).
		Scan(&p.ClientName, &p.RedirectURI, &p.Scopes, &p.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("oauth pending request: %w", err)
	}
	return &p, nil
}

func (r *Repository) ApproveRequest(ctx context.Context, id, userID, codeHash string, codeTTL time.Duration) (*domain.AuthRequest, error) {
	return r.decide(ctx, `UPDATE mcp_auth_requests
		SET user_id = $2, decided_at = now(), code_hash = $3, code_expires_at = now() + $4::interval`,
		id, userID, codeHash, codeTTL)
}

func (r *Repository) DenyRequest(ctx context.Context, id, userID string) (*domain.AuthRequest, error) {
	return r.decide(ctx, "UPDATE mcp_auth_requests SET user_id = $2, decided_at = now()", id, userID)
}

func (r *Repository) decide(ctx context.Context, update, id string, args ...any) (*domain.AuthRequest, error) {
	if !isUUID(id) {
		return nil, nil
	}
	var a domain.AuthRequest
	err := r.q.QueryRow(ctx, update+`
		WHERE id = $1 AND decided_at IS NULL AND expires_at > now()
		RETURNING client_id, redirect_uri, state, scopes, code_challenge`, append([]any{id}, args...)...).
		Scan(&a.ClientID, &a.RedirectURI, &a.State, &a.Scopes, &a.CodeChallenge)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("oauth decide request: %w", err)
	}
	return &a, nil
}

func isUUID(text string) bool {
	return uuidPattern.MatchString(text)
}
