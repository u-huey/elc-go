package presentation

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/u-huey/elc-go/internal/mcp/domain"
	"github.com/u-huey/elc-go/internal/mcp/infrastructure"
)

const earlierReports = 5

type khiTuoiResult struct {
	SEO     any              `json:"seo"`
	Earlier []domain.SEOView `json:"seo_earlier,omitempty"`
	Leads   khiTuoiLeads     `json:"leads"`
}

type khiTuoiLeads struct {
	domain.Period
	CountedOn string         `json:"counted_on"`
	Total     int            `json:"total"`
	ByChannel map[string]int `json:"by_channel"`
	ByDay     map[string]int `json:"by_day,omitempty"`
}

func khiTuoiReport(ctx context.Context, pool *pgxpool.Pool, period domain.Period, today string, detail bool) (khiTuoiResult, error) {
	result := khiTuoiResult{SEO: domain.NotMeasured, Leads: khiTuoiLeads{
		Period: period, CountedOn: today,
		ByChannel: map[string]int{"form": 0, "zalo": 0, "messenger": 0, "hotline": 0},
	}}
	channels, err := infrastructure.KhiTuoiLeadsByChannel(ctx, pool, period)
	if err != nil {
		return result, err
	}
	for _, channel := range channels {
		result.Leads.ByChannel[channel.Key] = channel.Count
		result.Leads.Total += channel.Count
	}
	limit := 1
	if detail {
		limit += earlierReports
		days, err := infrastructure.KhiTuoiLeadsByDay(ctx, pool, period)
		if err != nil {
			return result, err
		}
		result.Leads.ByDay = countMap(days)
	}
	reports, err := infrastructure.SEOReportsUpTo(ctx, pool, period.To, limit)
	if err != nil {
		return result, err
	}
	for i, report := range reports {
		view, err := domain.ViewSEOReport(report)
		if err != nil {
			return result, err
		}
		if i == 0 {
			result.SEO = view
		} else {
			result.Earlier = append(result.Earlier, view)
		}
	}
	return result, nil
}

func countMap(counts []infrastructure.Count) map[string]int {
	result := make(map[string]int, len(counts))
	for _, count := range counts {
		result[count.Key] = count.Count
	}
	return result
}
