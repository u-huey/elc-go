package infrastructure

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/u-huey/elc-go/internal/mcp/domain"
	"github.com/u-huey/elc-go/internal/platform/db"
)

func StaffAccounts(ctx context.Context, q db.Querier) ([]domain.Account, error) {
	rows, err := q.Query(ctx, `SELECT COALESCE(NULLIF(btrim(name), ''), 'chưa đặt tên'), role::text
		FROM users WHERE status = 'active' AND role IN ('user', 'admin', 'super_admin')`)
	if err != nil {
		return nil, fmt.Errorf("mcp accounts: %w", err)
	}
	accounts, err := pgx.CollectRows(rows, pgx.RowToStructByPos[domain.Account])
	if err != nil {
		return nil, fmt.Errorf("mcp accounts: %w", err)
	}
	return accounts, nil
}
