package presentation

import (
	"github.com/jackc/pgx/v5/pgxpool"

	changesapplication "github.com/u-huey/elc-go/internal/changes/application"
	"github.com/u-huey/elc-go/internal/mcp/application"
)

func Tools(pool *pgxpool.Pool, changes *changesapplication.Service) []Tool {
	return []Tool{
		findTool(pool),
		getTool(pool, changes),
		reportTool(pool),
		ChangesTool(changes, pool),
	}
}

func WriteTools(pool *pgxpool.Pool, changes *changesapplication.Service, appURL, imageBase string) []Tool {
	return []Tool{
		describeTool(pool, changes),
		proposeTool(application.Proposer{Changes: changes, DB: pool, ImageBase: imageBase}, appURL),
		withdrawTool(pool, changes),
	}
}
