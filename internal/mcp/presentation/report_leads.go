package presentation

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/u-huey/elc-go/internal/mcp/domain"
	"github.com/u-huey/elc-go/internal/mcp/infrastructure"
)

const (
	topValues       = 10
	topValuesDetail = 50
	daysShownByDay  = 31
	daysDetailByDay = 92
	restKey         = "còn lại"
)

type leadsResult struct {
	domain.Period
	CountedOn string         `json:"counted_on"`
	Total     int            `json:"total"`
	ByDay     map[string]int `json:"by_day,omitempty"`
	ByMonth   map[string]int `json:"by_month,omitempty"`
	ByType    map[string]int `json:"by_lead_type"`
	ByChannel map[string]int `json:"by_channel"`
	ByStatus  map[string]int `json:"by_status"`
	Pages     map[string]int `json:"untrusted_by_page"`
	Sources   map[string]int `json:"untrusted_by_source"`
	SubTypes  map[string]int `json:"untrusted_by_sub_type"`
}

func leadsReport(ctx context.Context, pool *pgxpool.Pool, period domain.Period, today string, detail bool) (leadsResult, error) {
	result := leadsResult{
		Period: period, CountedOn: today,
		ByType:    map[string]int{"product": 0, "service": 0, "project": 0, "general": 0},
		ByChannel: map[string]int{"form": 0, "zalo": 0, "messenger": 0, "hotline": 0},
		ByStatus:  map[string]int{"new": 0, "contacted": 0, "converted": 0, "closed": 0},
		Pages:     map[string]int{}, Sources: map[string]int{}, SubTypes: map[string]int{},
	}
	rows, err := infrastructure.LeadCounts(ctx, pool, period)
	if err != nil {
		return result, err
	}
	dates, shownDates := map[string]int{}, 0
	byDay := spansAtMost(period, daysShownByDay) || (detail && spansAtMost(period, daysDetailByDay))
	if byDay {
		result.ByDay = dates
	} else {
		result.ByMonth = dates
		shownDates = len("2006-01")
	}
	limit := topValues
	if detail {
		limit = topValuesDetail
	}
	for _, row := range rows {
		switch row.Dimension {
		case "day":
			key := row.Key
			if shownDates > 0 {
				key = key[:shownDates]
			}
			dates[key] += row.Count
		case "lead_type":
			result.ByType[row.Key] = row.Count
			result.Total += row.Count
		case "channel":
			result.ByChannel[row.Key] = row.Count
		case "status":
			result.ByStatus[row.Key] = row.Count
		case "page":
			addTop(result.Pages, row, limit)
		case "source":
			addTop(result.Sources, row, limit)
		case "sub_type":
			addTop(result.SubTypes, row, limit)
		}
	}
	return result, nil
}

func addTop(values map[string]int, row infrastructure.LeadCount, limit int) {
	if len(values) < limit {
		values[row.Key] = row.Count
		return
	}
	values[restKey] += row.Count
}

func spansAtMost(period domain.Period, days int) bool {
	from, _ := time.Parse(time.DateOnly, period.From)
	return period.To <= from.AddDate(0, 0, days-1).Format(time.DateOnly)
}
