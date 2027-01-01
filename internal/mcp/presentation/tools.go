package presentation

import "github.com/jackc/pgx/v5/pgxpool"

func Tools(pool *pgxpool.Pool) []Tool {
	return []Tool{
		reportTool(pool),
	}
}
