package presentation

import (
	"github.com/jackc/pgx/v5/pgxpool"

	changesapplication "github.com/u-huey/elc-go/internal/changes/application"
)

func Tools(pool *pgxpool.Pool, changes *changesapplication.Service) []Tool {
	return []Tool{
		findTool(pool),
		reportTool(pool),
		ChangesTool(changes, pool),
	}
}
