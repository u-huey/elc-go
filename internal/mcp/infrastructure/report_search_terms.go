package infrastructure

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const minSearches = 3

type SearchTerm struct {
	Term        string
	Searches    int
	ZeroResults int
}

func SearchTerms(ctx context.Context, pool *pgxpool.Pool, since time.Time, limit int) ([]SearchTerm, error) {
	rows, err := pool.Query(ctx, `
		SELECT event_label, count(*), count(*) FILTER (WHERE metadata->>'results' = '0')
		FROM tracking_events
		WHERE event_name = 'search' AND created_at >= $1 AND event_label IS NOT NULL
		GROUP BY event_label
		HAVING count(*) >= $2
		ORDER BY count(*) DESC, event_label
		LIMIT $3`, since, minSearches, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[SearchTerm])
}
