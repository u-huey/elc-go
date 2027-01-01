package infrastructure

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/u-huey/elc-go/internal/platform/db"
)

type Staff struct {
	Name string `json:"name"`
	Role string `json:"role"`
}

func StaffByID(ctx context.Context, q db.Querier, ids []string) (map[string]Staff, error) {
	rows, err := q.Query(ctx, `SELECT id::text, COALESCE(NULLIF(name, ''), 'chưa đặt tên'), role::text
		FROM users WHERE id = ANY($1::text[]::uuid[])`, ids)
	if err != nil {
		return nil, fmt.Errorf("mcp staff: %w", err)
	}
	staff := map[string]Staff{}
	var id string
	var person Staff
	_, err = pgx.ForEachRow(rows, []any{&id, &person.Name, &person.Role}, func() error {
		staff[id] = person
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("mcp staff: %w", err)
	}
	return staff, nil
}
