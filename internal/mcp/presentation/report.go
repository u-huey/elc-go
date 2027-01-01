package presentation

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	authdomain "github.com/u-huey/elc-go/internal/auth/domain"
	"github.com/u-huey/elc-go/internal/mcp/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
)

const reportDescription = "Số liệu website, chỉ đếm, không có dữ liệu cá nhân. " +
	"name=khi_tuoi: lần đo mới nhất (tính đến ngày to) về việc AI và Google nhắc tới ELC ở chủ đề khí tươi, " +
	"và số khách liên hệ khí tươi theo kênh từ from đến to (YYYY-MM-DD, giờ Việt Nam, mặc định 90 ngày tới hôm nay). " +
	"detail=true thêm số khách theo ngày và các lần đo trước. \"không đo được\" khác với 0."

type reportInput struct {
	Name   string `json:"name" jsonschema:"khi_tuoi"`
	From   string `json:"from,omitempty" jsonschema:"YYYY-MM-DD"`
	To     string `json:"to,omitempty" jsonschema:"YYYY-MM-DD"`
	Detail bool   `json:"detail,omitempty"`
}

func reportTool(pool *pgxpool.Pool) Tool {
	return ReadOnlyTool("report", reportDescription, authdomain.CanWriteContent,
		func(ctx context.Context, in reportInput) (any, error) {
			now := time.Now()
			period, err := domain.ParsePeriod(in.From, in.To, now)
			if err != nil {
				return nil, err
			}
			today := now.In(domain.Vietnam).Format(time.DateOnly)
			switch in.Name {
			case "khi_tuoi":
				return khiTuoiReport(ctx, pool, period, today, in.Detail)
			}
			return nil, apperr.NewValidationError("name không hợp lệ", nil)
		})
}
