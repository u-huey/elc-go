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

func (r *Repository) AddRegisteredClient(ctx context.Context, client domain.Client, maxUnused int) (bool, error) {
	tag, err := r.q.Exec(ctx, `
		INSERT INTO mcp_clients (client_id, source, name, redirect_uris)
		SELECT $1, $2, $3, $4
		WHERE (SELECT count(*) FROM mcp_clients WHERE last_used_at IS NULL) < $5`,
		client.ID, client.Source, client.Name, client.RedirectURIs, maxUnused)
	if err != nil {
		return false, fmt.Errorf("oauth add registered client: %w", err)
	}
	return tag.RowsAffected() == 1, nil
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
		`DELETE FROM mcp_clients c WHERE last_used_at IS NULL AND created_at < now() - interval '24 hours'
			AND NOT EXISTS (SELECT 1 FROM mcp_grants g WHERE g.client_id = c.client_id)
			AND NOT EXISTS (SELECT 1 FROM mcp_auth_requests r WHERE r.client_id = c.client_id AND r.expires_at > now())`,
		"DELETE FROM mcp_audit WHERE at < now() - interval '12 months'",
	} {
		if _, err := r.q.Exec(ctx, query); err != nil {
			return fmt.Errorf("oauth purge: %w", err)
		}
	}
	return nil
}
