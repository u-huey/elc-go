package infrastructure

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/u-huey/elc-go/internal/oauth/domain"
)

var (
	_ domain.ClientRepository = (*Repository)(nil)
	_ domain.Purger           = (*Repository)(nil)
)

const idleClient = `c.last_used_at IS NULL
	AND NOT EXISTS (SELECT 1 FROM mcp_grants g WHERE g.client_id = c.client_id)
	AND NOT EXISTS (SELECT 1 FROM mcp_auth_requests r
		WHERE r.client_id = c.client_id AND GREATEST(r.expires_at, r.code_expires_at) > now())`

func (r *Repository) AddRegisteredClient(ctx context.Context, client domain.Client, maxIdle int) error {
	_, err := r.q.Exec(ctx, `
		WITH dropped AS (
			DELETE FROM mcp_clients WHERE client_id IN (
				SELECT c.client_id FROM mcp_clients c WHERE `+idleClient+`
				ORDER BY c.created_at DESC, c.client_id OFFSET $5 - 1
			)
		)
		INSERT INTO mcp_clients (client_id, source, name, redirect_uris) VALUES ($1, $2, $3, $4)`,
		client.ID, client.Source, client.Name, client.RedirectURIs, maxIdle)
	if err != nil {
		return fmt.Errorf("oauth add registered client: %w", err)
	}
	return nil
}

func (r *Repository) SaveDocumentClient(ctx context.Context, client domain.Client) error {
	_, err := r.q.Exec(ctx, `
		INSERT INTO mcp_clients (client_id, source, name, redirect_uris) VALUES ($1, $2, $3, $4)
		ON CONFLICT (client_id) DO UPDATE
		SET name = EXCLUDED.name, redirect_uris = EXCLUDED.redirect_uris, created_at = now()`,
		client.ID, client.Source, client.Name, client.RedirectURIs)
	if err != nil {
		return fmt.Errorf("oauth save document client: %w", err)
	}
	return nil
}

func (r *Repository) FindClient(ctx context.Context, id string) (*domain.Client, error) {
	var c domain.Client
	err := r.q.QueryRow(ctx, "SELECT client_id, source, name, redirect_uris FROM mcp_clients WHERE client_id = $1", id).
		Scan(&c.ID, &c.Source, &c.Name, &c.RedirectURIs)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("oauth find client: %w", err)
	}
	return &c, nil
}

func (r *Repository) Purge(ctx context.Context) error {
	for _, query := range []string{
		"DELETE FROM mcp_tokens WHERE expires_at < now()",
		"DELETE FROM mcp_auth_requests WHERE expires_at < now() - interval '1 day'",
		"DELETE FROM mcp_clients c WHERE c.created_at < now() - interval '24 hours' AND " + idleClient,
		"DELETE FROM mcp_audit WHERE at < now() - interval '12 months'",
	} {
		if _, err := r.q.Exec(ctx, query); err != nil {
			return fmt.Errorf("oauth purge: %w", err)
		}
	}
	return nil
}
