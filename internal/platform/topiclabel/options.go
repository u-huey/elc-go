package topiclabel

import (
	"context"
	"fmt"

	"github.com/u-huey/elc-go/internal/platform/db"
)

const derivedQuery = `
	SELECT $1::text || slug, name FROM (
		SELECT slug, name FROM group_categories WHERE deleted_at IS NULL
		UNION SELECT slug, name FROM categories WHERE deleted_at IS NULL
	) systems
	UNION ALL
	SELECT $2::text || slug, name FROM brands WHERE deleted_at IS NULL
	ORDER BY 2`

func Options(ctx context.Context, q db.Querier) ([]Option, error) {
	rows, err := q.Query(ctx, derivedQuery, categoryPrefix, brandPrefix)
	if err != nil {
		return nil, fmt.Errorf("topic label options: %w", err)
	}
	defer rows.Close()

	options := append([]Option{}, fixed...)
	for rows.Next() {
		var o Option
		if err := rows.Scan(&o.Value, &o.Name); err != nil {
			return nil, fmt.Errorf("topic label options scan: %w", err)
		}
		options = append(options, o)
	}
	return options, rows.Err()
}
