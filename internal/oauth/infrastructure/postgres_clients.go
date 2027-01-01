package infrastructure

import (
	"context"
	"fmt"

	"github.com/u-huey/elc-go/internal/oauth/domain"
)

var _ domain.ClientRepository = (*Repository)(nil)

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
