package infrastructure

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/u-huey/elc-go/internal/oauth/domain"
)

var _ domain.RequestRepository = (*Repository)(nil)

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
