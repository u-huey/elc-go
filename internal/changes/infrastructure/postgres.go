package infrastructure

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
)

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) Read() domain.Repository {
	return &repository{q: s.pool}
}

func (s *Store) InTx(ctx context.Context, fn func(domain.Repository, db.Querier) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("changes begin: %w", err)
	}
	defer tx.Rollback(context.WithoutCancel(ctx))
	if err := fn(&repository{q: tx}, tx); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("changes commit: %w", err)
	}
	return nil
}

type repository struct {
	q db.Querier
}

const userName = "COALESCE(NULLIF(u.name, ''), u.email)"

const selectChange = `SELECT c.id, c.entity_type, c.entity_id, c.action, c.title, c.payload, c.before,
	c.status, c.version, c.authors::text[], c.requested_by, ` + userName + `, c.decided_by,
	CASE WHEN c.status = 'rejected' THEN COALESCE((SELECT e.reason FROM content_change_events e
		WHERE e.change_id = c.id AND e.event = 'rejected' ORDER BY e.id DESC LIMIT 1), '') ELSE '' END,
	c.via, c.created_at, c.updated_at
	FROM content_changes c JOIN users u ON u.id = c.requested_by `

func scanChange(row pgx.Row) (*domain.Change, error) {
	var c domain.Change
	err := row.Scan(&c.ID, &c.EntityType, &c.EntityID, &c.Action, &c.Title, &c.Payload, &c.Before,
		&c.Status, &c.Version, &c.Authors, &c.RequestedBy, &c.RequestedByName, &c.DecidedBy,
		&c.Reason, &c.Via, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("changes scan: %w", err)
	}
	return &c, nil
}

func (r *repository) Get(ctx context.Context, id string, lock bool) (*domain.Change, error) {
	query := selectChange + "WHERE c.id = $1"
	if lock {
		query += " FOR UPDATE OF c"
	}
	return scanChange(r.q.QueryRow(ctx, query, id))
}

func (r *repository) LockOpen(ctx context.Context, entityType, entityID string) (*domain.Change, error) {
	return scanChange(r.q.QueryRow(ctx, selectChange+
		"WHERE c.entity_type = $1 AND c.entity_id = $2 AND c.status IN ('pending', 'rejected') FOR UPDATE OF c",
		entityType, entityID))
}

func (r *repository) Save(ctx context.Context, c *domain.Change) error {
	var row pgx.Row
	if c.ID == "" {
		row = r.q.QueryRow(ctx, `
			INSERT INTO content_changes (entity_type, entity_id, action, title, payload, before, status, version, authors, requested_by, via)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9::text[]::uuid[], $10, $11)
			RETURNING id, created_at, updated_at, (SELECT `+userName+` FROM users u WHERE u.id = $10)`,
			c.EntityType, c.EntityID, c.Action, c.Title, c.Payload, c.Before, c.Status, c.Version, c.Authors, c.RequestedBy, c.Via)
	} else {
		row = r.q.QueryRow(ctx, `
			UPDATE content_changes SET action = $2, title = $3, payload = $4, before = $5, status = $6,
				version = $7, authors = $8::text[]::uuid[], decided_by = $9, entity_id = $10, via = $11, updated_at = now()
			WHERE id = $1
			RETURNING id, created_at, updated_at, (SELECT `+userName+` FROM users u WHERE u.id = requested_by)`,
			c.ID, c.Action, c.Title, c.Payload, c.Before, c.Status, c.Version, c.Authors, c.DecidedBy, c.EntityID, c.Via)
	}
	err := row.Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt, &c.RequestedByName)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.ConstraintName == "content_changes_one_open" {
		return apperr.NewConflictError("nội dung này vừa có yêu cầu khác, thử lại")
	}
	if err != nil {
		return fmt.Errorf("changes save: %w", err)
	}
	return nil
}

func (r *repository) AddEvent(ctx context.Context, changeID string, e domain.Event) error {
	_, err := r.q.Exec(ctx, "INSERT INTO content_change_events (change_id, event, actor, reason, via) VALUES ($1, $2, $3, NULLIF($4, ''), $5)",
		changeID, e.Name, e.Actor, e.Reason, cmp.Or(e.Via, domain.ViaAdmin))
	if err != nil {
		return fmt.Errorf("changes event: %w", err)
	}
	return nil
}

func (r *repository) Events(ctx context.Context, changeID string) ([]domain.Event, error) {
	rows, err := r.q.Query(ctx, `SELECT e.event, e.actor, `+userName+`, COALESCE(e.reason, ''), e.via, e.at
		FROM content_change_events e JOIN users u ON u.id = e.actor WHERE e.change_id = $1 ORDER BY e.id`, changeID)
	if err != nil {
		return nil, fmt.Errorf("changes events: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Event, error) {
		var e domain.Event
		return e, row.Scan(&e.Name, &e.Actor, &e.ActorName, &e.Reason, &e.Via, &e.At)
	})
}

func (r *repository) List(ctx context.Context, f domain.Filter) ([]*domain.Change, int, error) {
	where, args := []string{"true"}, []any{}
	add := func(condition string, value any) {
		args = append(args, value)
		where = append(where, fmt.Sprintf(condition, len(args)))
	}
	if f.Status != "" {
		add("c.status = $%d", f.Status)
	}
	if f.EntityType != "" {
		add("c.entity_type = $%d", f.EntityType)
	}
	if f.EntityID != "" {
		add("c.entity_id = $%d", f.EntityID)
	}
	if f.Author != "" {
		add("$%d::uuid = ANY(c.authors)", f.Author)
	}
	condition := "WHERE " + strings.Join(where, " AND ")

	var total int
	if err := r.q.QueryRow(ctx, "SELECT count(*) FROM content_changes c "+condition, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("changes count: %w", err)
	}
	args = append(args, f.Limit, f.Offset)
	rows, err := r.q.Query(ctx, selectChange+condition+
		fmt.Sprintf(" ORDER BY c.updated_at DESC, c.id LIMIT $%d OFFSET $%d", len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 0, fmt.Errorf("changes list: %w", err)
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*domain.Change, error) { return scanChange(row) })
	if err != nil {
		return nil, 0, fmt.Errorf("changes list: %w", err)
	}
	return list, total, nil
}
