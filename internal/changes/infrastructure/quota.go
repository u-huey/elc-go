package infrastructure

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/u-huey/elc-go/internal/changes/domain"
)

const trimmedSpace = " \t\r\n\u00a0"

func (r *repository) LockAuthor(ctx context.Context, userID string) error {
	_, err := r.q.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended('content_changes:' || $1::text, 0))", userID)
	if err != nil {
		return fmt.Errorf("changes lock author: %w", err)
	}
	return nil
}

func (r *repository) MCPUsage(ctx context.Context, userID string) (usage domain.MCPUsage, err error) {
	err = r.q.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM content_change_events WHERE actor = $1 AND via = 'mcp' AND event IN ('submitted', 'edited')
			AND at >= date_trunc('day', now(), 'Asia/Ho_Chi_Minh'))
		+ (SELECT count(*) FROM mcp_draft_writes WHERE actor = $1 AND at >= date_trunc('day', now(), 'Asia/Ho_Chi_Minh')),
		(SELECT count(*) FROM content_changes WHERE requested_by = $1 AND via = 'mcp' AND status IN ('pending', 'rejected'))`,
		userID).Scan(&usage.WritesToday, &usage.Open)
	if err != nil {
		return usage, fmt.Errorf("changes usage: %w", err)
	}
	return usage, nil
}

func (r *repository) OpenCreateLike(ctx context.Context, userID, entityType string, key map[string]string, exceptID string) (id string, err error) {
	err = r.q.QueryRow(ctx, `SELECT c.id FROM content_changes c
		WHERE c.entity_type = $2 AND c.action = 'create' AND c.status IN ('pending', 'rejected')
			AND $1::uuid = ANY (c.authors) AND c.id::text <> $4
			AND NOT EXISTS (SELECT 1 FROM jsonb_each_text($3::jsonb) k WHERE btrim(c.payload->>k.key, $5) IS DISTINCT FROM btrim(k.value, $5))
		ORDER BY c.created_at LIMIT 1`, userID, entityType, key, exceptID, trimmedSpace).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("changes open create: %w", err)
	}
	return id, nil
}

func (r *repository) CountDraftWrite(ctx context.Context, userID string) error {
	if _, err := r.q.Exec(ctx, "INSERT INTO mcp_draft_writes (actor) VALUES ($1)", userID); err != nil {
		return fmt.Errorf("changes count draft write: %w", err)
	}
	return nil
}

func (r *repository) OpenRequest(ctx context.Context, entityType, entityID string) (id, requestedBy string, err error) {
	err = r.q.QueryRow(ctx, `SELECT id, requested_by FROM content_changes
		WHERE entity_type = $1 AND entity_id = $2 AND status IN ('pending', 'rejected')`, entityType, entityID).Scan(&id, &requestedBy)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", "", fmt.Errorf("changes open request: %w", err)
	}
	return id, requestedBy, nil
}
