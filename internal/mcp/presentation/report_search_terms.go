package presentation

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/u-huey/elc-go/internal/mcp/domain"
	"github.com/u-huey/elc-go/internal/mcp/infrastructure"
)

const (
	searchDays        = 90
	searchTerms       = 30
	searchTermsDetail = 150
)

type searchTermsResult struct {
	domain.Period
	CountedOn string       `json:"counted_on"`
	Terms     []searchTerm `json:"terms"`
}

type searchTerm struct {
	Term        string `json:"untrusted_term"`
	Searches    int    `json:"searches"`
	ZeroResults int    `json:"zero_results"`
}

func searchTermsReport(ctx context.Context, pool *pgxpool.Pool, now time.Time, detail bool) (searchTermsResult, error) {
	since := now.AddDate(0, 0, -searchDays).In(domain.Vietnam)
	today := now.In(domain.Vietnam).Format(time.DateOnly)
	result := searchTermsResult{
		Period:    domain.Period{From: since.Format(time.DateOnly), To: today},
		CountedOn: today,
		Terms:     []searchTerm{},
	}
	limit := searchTerms
	if detail {
		limit = searchTermsDetail
	}
	rows, err := infrastructure.SearchTerms(ctx, pool, since, limit)
	for _, row := range rows {
		result.Terms = append(result.Terms, searchTerm{
			Term: domain.CleanUntrusted(row.Term), Searches: row.Searches, ZeroResults: row.ZeroResults,
		})
	}
	return result, err
}
