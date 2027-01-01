package presentation

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/u-huey/elc-go/internal/mcp/infrastructure"
)

type overviewResult struct {
	CountedOn string                    `json:"counted_on"`
	Content   map[string]map[string]int `json:"content"`
}

func overviewReport(ctx context.Context, pool *pgxpool.Pool, today string) (overviewResult, error) {
	content, err := infrastructure.ContentOverview(ctx, pool)
	return overviewResult{CountedOn: today, Content: content}, err
}
