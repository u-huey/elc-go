package presentation

import (
	"context"

	authdomain "github.com/u-huey/elc-go/internal/auth/domain"
	changesapplication "github.com/u-huey/elc-go/internal/changes/application"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/mcp/application"
	"github.com/u-huey/elc-go/internal/mcp/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
)

const withdrawDescription = "Rút một đề xuất đang mở mà người dùng là người soạn, kể cả gửi từ trang admin. " +
	"Chỉ gọi khi người dùng yêu cầu rút; rút rồi không mở lại được, muốn tiếp thì gửi đề xuất mới."

type withdrawInput struct {
	ChangeID string `json:"change_id" jsonschema:"id của yêu cầu, lấy từ changes"`
	Version  int    `json:"version" jsonschema:"version hiện tại của yêu cầu, lấy từ changes"`
}

type withdrawOutput struct {
	ChangeID string `json:"change_id"`
	Status   string `json:"status"`
}

func withdrawTool(q db.Querier, changeService *changesapplication.Service) Tool {
	return WriteTool("withdraw", withdrawDescription, authdomain.CanWriteContent,
		func(ctx context.Context, in withdrawInput) (withdrawOutput, ChangeRef, error) {
			if !domain.IsID(in.ChangeID) || in.Version < 1 {
				return withdrawOutput{}, ChangeRef{}, apperr.NewValidationError("cần change_id và version lấy từ changes", nil)
			}
			change, err := changeService.Withdraw(ctx, in.ChangeID, IdentityFrom(ctx).UserID, in.Version, changes.ViaMCP)
			if err != nil {
				return withdrawOutput{}, ChangeRef{ChangeID: in.ChangeID}, application.Explain(ctx, q, err)
			}
			return withdrawOutput{ChangeID: change.ID, Status: string(change.Status)},
				ChangeRef{EntityType: change.EntityType, EntityID: change.EntityID, ChangeID: change.ID}, nil
		})
}
