package infrastructure

import (
	"context"
	"fmt"
	"time"

	"github.com/u-huey/elc-go/internal/oauth/domain"
)

var _ domain.RequestRepository = (*Repository)(nil)

func (r *Repository) AddRequest(ctx context.Context, request domain.AuthRequest, ttl time.Duration) (string, error) {
	var id string
	err := r.q.QueryRow(ctx, `
		INSERT INTO mcp_auth_requests (client_id, redirect_uri, state, scopes, code_challenge, expires_at)
		VALUES ($1, $2, $3, $4, $5, now() + $6::interval) RETURNING id`,
		request.ClientID, request.RedirectURI, request.State, request.Scopes, request.CodeChallenge, ttl).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("oauth add request: %w", err)
	}
	return id, nil
}
