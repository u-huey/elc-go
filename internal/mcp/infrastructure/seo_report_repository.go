package infrastructure

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/u-huey/elc-go/internal/mcp/domain"
)

func UpsertSEOReport(ctx context.Context, pool *pgxpool.Pool, report domain.SEOReport) error {
	_, err := pool.Exec(ctx, `
		INSERT INTO seo_reports (measured_on, data) VALUES ($1, $2)
		ON CONFLICT (measured_on) DO UPDATE SET data = EXCLUDED.data, updated_at = now()`,
		report.MeasuredOn, report.Data)
	return err
}
