package infrastructure

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/u-huey/elc-go/internal/oauth/domain"
)

var _ domain.ConnectionRepository = (*Repository)(nil)

func (r *Repository) ConnectionsVisibleTo(ctx context.Context, viewerID string) ([]domain.Connection, error) {
	rows, err := r.q.Query(ctx, `
		SELECT g.id, c.name, g.redirect_host, g.scopes, COALESCE(owner.name, ''), owner.role::text,
			g.user_id = viewer.id, g.created_at, g.last_used_at
		FROM mcp_grants g
		JOIN mcp_clients c ON c.client_id = g.client_id
		JOIN users owner ON owner.id = g.user_id
		JOIN users viewer ON viewer.id = $1
		WHERE g.revoked_at IS NULL
			AND (g.user_id = viewer.id OR viewer.role = 'super_admin')
			AND EXISTS (SELECT 1 FROM mcp_tokens t
				WHERE t.grant_id = g.id AND t.used_at IS NULL AND t.expires_at > now())
		ORDER BY g.created_at DESC, g.id`, viewerID)
	if err != nil {
		return nil, fmt.Errorf("oauth connections: %w", err)
	}
	connections, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Connection, error) {
		var c domain.Connection
		return c, row.Scan(&c.ID, &c.ClientName, &c.RedirectHost, &c.Scopes, &c.UserName, &c.Role,
			&c.Mine, &c.CreatedAt, &c.LastUsedAt)
	})
	if err != nil {
		return nil, fmt.Errorf("oauth connections: %w", err)
	}
	return connections, nil
}

func (r *Repository) Disconnect(ctx context.Context, id, actorID string) (bool, error) {
	if !isUUID(id) {
		return false, nil
	}
	tag, err := r.q.Exec(ctx, `
		UPDATE mcp_grants g SET revoked_at = now(), revoke_reason = $3
		FROM users actor
		WHERE g.id = $1 AND g.revoked_at IS NULL AND actor.id = $2
			AND (g.user_id = actor.id OR actor.role = 'super_admin')`, id, actorID, domain.Disconnected)
	if err != nil {
		return false, fmt.Errorf("oauth disconnect: %w", err)
	}
	return tag.RowsAffected() == 1, nil
}
