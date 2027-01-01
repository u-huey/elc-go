package presentation

import (
	"context"
	"slices"
	"strings"

	authdomain "github.com/u-huey/elc-go/internal/auth/domain"
	changesapplication "github.com/u-huey/elc-go/internal/changes/application"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/mcp/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
	"github.com/u-huey/elc-go/internal/platform/topiclabel"
)

const describeDescription = "Cho biết bạn được đề xuất đổi gì. Không có type: các loại và hành động được phép, số lượt đề xuất còn lại hôm nay và số yêu cầu còn mở thêm được. " +
	"Có type: thêm các trường nhận được, kiểu, giới hạn, trường bắt buộc; body là true thì loại đó có bài viết, note là hệ quả cần nói với người dùng trước khi gửi. Gọi trước khi dùng propose."

type describeInput struct {
	Type string `json:"type,omitempty" jsonschema:"loại nội dung; bỏ trống để xem các loại được phép"`
}

type describeOutput struct {
	Types   []writableType      `json:"types,omitempty"`
	Actions []string            `json:"actions,omitempty"`
	Fields  []domain.WriteField `json:"fields,omitempty"`
	Body    bool                `json:"body,omitempty"`
	Note    string              `json:"note,omitempty"`
	Limits  *writeLimits        `json:"limits,omitempty"`
}

type writeLimits struct {
	WritesLeftToday int `json:"writes_left_today"`
	OpenLeft        int `json:"open_left"`
}

type writableType struct {
	Type    string   `json:"type"`
	Actions []string `json:"actions"`
}

func describeTool(q db.Querier, changeService *changesapplication.Service) Tool {
	return WriteGuideTool("describe", describeDescription, authdomain.CanWriteContent,
		func(ctx context.Context, in describeInput) (describeOutput, error) {
			caller := IdentityFrom(ctx)
			role := caller.Role
			switch {
			case in.Type == "":
				usage, err := changeService.MCPUsage(ctx, caller.UserID)
				return describeOutput{Types: writableTypes(role), Limits: &writeLimits{
					WritesLeftToday: max(0, changes.MaxMCPWritesPerDay-usage.WritesToday), OpenLeft: max(0, changes.MaxMCPOpen-usage.Open),
				}}, err
			case !slices.Contains(domain.WritableTypes, in.Type):
				return describeOutput{}, apperr.NewValidationError("type phải là một trong: "+strings.Join(domain.WritableTypes, ", "), nil)
			}
			fields, err := describeFields(ctx, q, in.Type)
			return describeOutput{
				Actions: domain.AllowedActions(in.Type, role), Fields: fields, Body: domain.HasArticle(in.Type), Note: domain.TypeNote(in.Type),
			}, err
		})
}

func writableTypes(role string) []writableType {
	var types []writableType
	for _, name := range domain.WritableTypes {
		if actions := domain.AllowedActions(name, role); len(actions) > 0 {
			types = append(types, writableType{Type: name, Actions: actions})
		}
	}
	return types
}

func describeFields(ctx context.Context, q db.Querier, contentType string) ([]domain.WriteField, error) {
	fields := slices.Clone(domain.WriteFields(contentType))
	i := slices.IndexFunc(fields, func(f domain.WriteField) bool { return f.Name == topiclabel.Field })
	if i < 0 {
		return fields, nil
	}
	labels, err := topiclabel.Options(ctx, q)
	if err != nil {
		return nil, err
	}
	for _, label := range labels {
		if contentType != "product" || topiclabel.CheckOwn([]string{label.Value}) == nil {
			fields[i].Options = append(fields[i].Options, label.Value)
		}
	}
	return fields, nil
}
