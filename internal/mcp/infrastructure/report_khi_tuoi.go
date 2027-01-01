package infrastructure

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/u-huey/elc-go/internal/mcp/domain"
)

const khiTuoiLeads = `FROM inquiries
	WHERE created_at >= ($1::text::date)::timestamp AT TIME ZONE 'Asia/Ho_Chi_Minh'
	  AND created_at < ($2::text::date + 1)::timestamp AT TIME ZONE 'Asia/Ho_Chi_Minh'
	  AND coalesce(qualify_data->>'pagePath','') || ' ' || coalesce(message,'') ~* 'khi-tuoi|gio-tuoi|khí tươi|gió tươi|menred|loc-khong-khi|loc-cap'`

type Count struct {
	Key   string
	Count int
}

func KhiTuoiLeadsByChannel(ctx context.Context, pool *pgxpool.Pool, period domain.Period) ([]Count, error) {
	return counts(ctx, pool, `SELECT channel, count(*) `+khiTuoiLeads+` GROUP BY 1`, period.From, period.To)
}

func KhiTuoiLeadsByDay(ctx context.Context, pool *pgxpool.Pool, period domain.Period) ([]Count, error) {
	return counts(ctx, pool, `SELECT ((created_at AT TIME ZONE 'Asia/Ho_Chi_Minh')::date)::text, count(*) `+
		khiTuoiLeads+` GROUP BY 1`, period.From, period.To)
}

func SEOReportsUpTo(ctx context.Context, pool *pgxpool.Pool, day string, limit int) ([]domain.SEOReport, error) {
	rows, err := pool.Query(ctx, `
		SELECT measured_on::text, data FROM seo_reports
		WHERE measured_on <= $1::text::date ORDER BY measured_on DESC LIMIT $2`, day, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (report domain.SEOReport, err error) {
		err = row.Scan(&report.MeasuredOn, &report.Data)
		return report, err
	})
}

func counts(ctx context.Context, pool *pgxpool.Pool, query string, args ...any) ([]Count, error) {
	rows, err := pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Count])
}
