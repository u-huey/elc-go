package infrastructure

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/u-huey/elc-go/internal/mcp/domain"
)

var knownSources = []string{
	"google", "facebook", "fb", "instagram", "ig", "zalo", "messenger", "youtube", "tiktok",
	"bing", "coccoc", "chatgpt.com", "gemini", "perplexity", "email", "gbp",
}

var staticPages = []string{
	"/", "/san-pham", "/dich-vu", "/du-an", "/tin-tuc", "/thong-tin", "/thu-vien", "/form",
}

type LeadCount struct {
	Dimension string
	Key       string
	Count     int
}

func LeadCounts(ctx context.Context, pool *pgxpool.Pool, period domain.Period) ([]LeadCount, error) {
	rows, err := pool.Query(ctx, `
		WITH slugs AS (SELECT regexp_replace(path, '.*/', '') AS slug FROM urls),
		leads AS (
			SELECT ((created_at AT TIME ZONE 'Asia/Ho_Chi_Minh')::date)::text AS day,
			       lead_type, channel, status,
			       CASE WHEN coalesce(qualify_data->>'pagePath', '') = '' THEN 'không rõ'
			            WHEN qualify_data->>'pagePath' = ANY($4)
			              OR qualify_data->>'pagePath' IN (SELECT path FROM urls) THEN qualify_data->>'pagePath'
			            ELSE 'khác' END AS page,
			       CASE WHEN coalesce(utm_source, '') = '' THEN 'không rõ'
			            WHEN lower(utm_source) = ANY($3) THEN lower(utm_source)
			            ELSE 'khác' END AS source,
			       CASE WHEN coalesce(sub_type, '') = '' THEN 'không rõ'
			            WHEN sub_type IN (SELECT slug FROM slugs) THEN sub_type
			            ELSE 'khác' END AS sub_type
			FROM inquiries
			WHERE created_at >= ($1::text::date)::timestamp AT TIME ZONE 'Asia/Ho_Chi_Minh'
			  AND created_at < ($2::text::date + 1)::timestamp AT TIME ZONE 'Asia/Ho_Chi_Minh'
		)
		SELECT d.dimension, left(d.key, 300), count(*)
		FROM leads, LATERAL (VALUES
			('day', day), ('lead_type', lead_type), ('channel', channel), ('status', status),
			('page', page), ('source', source), ('sub_type', sub_type)) AS d(dimension, key)
		GROUP BY d.dimension, d.key
		ORDER BY d.dimension, count(*) DESC, d.key`, period.From, period.To, knownSources, staticPages)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[LeadCount])
}
