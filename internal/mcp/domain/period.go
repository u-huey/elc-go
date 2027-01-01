package domain

import (
	"time"

	"github.com/u-huey/elc-go/internal/platform/apperr"
)

const periodDays = 90

var Vietnam = time.FixedZone("ICT", 7*60*60)

type Period struct {
	From string `json:"from"`
	To   string `json:"to"`
}

func ParsePeriod(from, to string, now time.Time) (Period, error) {
	if to == "" {
		to = now.In(Vietnam).Format(time.DateOnly)
	}
	end, err := time.Parse(time.DateOnly, to)
	if err != nil {
		return Period{}, invalidPeriod()
	}
	if from == "" {
		from = end.AddDate(0, 0, 1-periodDays).Format(time.DateOnly)
	}
	if !isDate(from) || from > to {
		return Period{}, invalidPeriod()
	}
	return Period{From: from, To: to}, nil
}

func invalidPeriod() error {
	return apperr.NewValidationError("from, to phải dạng YYYY-MM-DD và from <= to", nil)
}
