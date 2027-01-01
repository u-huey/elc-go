package infrastructure

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/u-huey/elc-go/internal/mcp/domain"
	"github.com/u-huey/elc-go/internal/platform/db"
)

const itemFields = `m.extra || jsonb_build_object(
	'id', m.id, 'name', m.name, 'status', m.state,
	'path', (SELECT u.path FROM urls u WHERE u.entity_table = m.tbl AND u.entity_id::text = m.id
		AND u.status IN ('live', 'draft') ORDER BY u.status DESC LIMIT 1),
	$1::text, to_char(m.dated AT TIME ZONE 'Asia/Ho_Chi_Minh', 'YYYY-MM-DD HH24:MI'))`

const findHead = `
WITH matched AS (
	SELECT s.*, count(*) OVER () AS total FROM (`

const findTail = `) s
	WHERE NOT EXISTS (
			SELECT 1 FROM regexp_split_to_table(btrim($2), '\s+') AS word
			WHERE strpos(lower(immutable_unaccent(s.search)), lower(immutable_unaccent(word))) = 0)
		AND CASE $3 WHEN 'all' THEN true WHEN '' THEN s.state IS DISTINCT FROM 'deleted' ELSE s.state = $3 END
	ORDER BY s.dated DESC NULLS LAST, s.id
	LIMIT $4
)
SELECT m.total, ` + itemFields + `
FROM matched m ORDER BY m.dated DESC NULLS LAST, m.id`

func Find(ctx context.Context, pool *pgxpool.Pool, caller string, filter domain.FindFilter) (domain.Found, error) {
	source := findSources[filter.Type]
	rows, err := pool.Query(ctx, findHead+source.sql+findTail,
		source.dateField, filter.Query, filter.Status, filter.Limit)
	if err != nil {
		return domain.Found{}, err
	}
	found := domain.Found{Items: []map[string]any{}}
	var fields map[string]any
	_, err = pgx.ForEachRow(rows, []any{&found.Total, &fields}, func() error {
		found.Items = append(found.Items, domain.Outgoing(fields))
		fields = nil
		return nil
	})
	if err != nil {
		return found, err
	}
	return found, nameDrafters(ctx, pool, caller, found.Items)
}

func ItemExists(ctx context.Context, q db.Querier, contentType, id string) (exists bool, err error) {
	err = q.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM ("+findSources[contentType].sql+") m WHERE m.id = $1 AND m.state <> 'deleted')", id).Scan(&exists)
	return exists, err
}

func NotAlive(ctx context.Context, q db.Querier, contentType string, ids []string) (gone []string, err error) {
	for _, id := range ids {
		alive, err := ItemExists(ctx, q, contentType, id)
		if err != nil {
			return nil, err
		}
		if !alive {
			gone = append(gone, id)
		}
	}
	return gone, nil
}
