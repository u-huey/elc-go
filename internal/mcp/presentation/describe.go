package presentation

import (
	"context"
	"slices"
	"strings"

	authdomain "github.com/u-huey/elc-go/internal/auth/domain"
	"github.com/u-huey/elc-go/internal/mcp/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
	"github.com/u-huey/elc-go/internal/platform/topiclabel"
)

const describeDescription = "Cho biết bạn được đề xuất đổi gì. Không có type: các loại và hành động được phép. " +
	"Có type: thêm các trường nhận được, kiểu, giới hạn, trường bắt buộc; body là true thì loại đó có bài viết. Gọi trước khi dùng propose."

type describeInput struct {
	Type string `json:"type,omitempty" jsonschema:"news, page, service hoặc faq"`
}

type describeOutput struct {
	Types   []writableType      `json:"types,omitempty"`
	Actions []string            `json:"actions,omitempty"`
	Fields  []domain.WriteField `json:"fields,omitempty"`
	Body    bool                `json:"body,omitempty"`
}

type writableType struct {
	Type    string   `json:"type"`
	Actions []string `json:"actions"`
}

func describeTool(q db.Querier) Tool {
	return WriteGuideTool("describe", describeDescription, authdomain.CanWriteContent,
		func(ctx context.Context, in describeInput) (describeOutput, error) {
			role := IdentityFrom(ctx).Role
			switch {
			case in.Type == "":
				return describeOutput{Types: writableTypes(role)}, nil
			case !slices.Contains(domain.WritableTypes, in.Type):
				return describeOutput{}, apperr.NewValidationError("type phải là một trong: "+strings.Join(domain.WritableTypes, ", "), nil)
			}
			fields, err := describeFields(ctx, q, in.Type)
			return describeOutput{
				Actions: domain.AllowedActions(in.Type, role), Fields: fields, Body: domain.HasArticle(in.Type),
			}, err
		})
}

func writableTypes(role string) []writableType {
	types := make([]writableType, len(domain.WritableTypes))
	for i, name := range domain.WritableTypes {
		types[i] = writableType{Type: name, Actions: domain.AllowedActions(name, role)}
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
		fields[i].Options = append(fields[i].Options, label.Value)
	}
	return fields, nil
}
