package application

import (
	"context"
	"errors"

	"github.com/u-huey/elc-go/internal/attribute/domain"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
)

func WithCategories(ctx context.Context, repo domain.AttributeDefinitionRepository, open *changes.Change, id string, edit func([]string) []string) (map[string]any, error) {
	payload := map[string]any{}
	var pending UpdateAttributeDefinitionRequest
	if open != nil {
		if open.Action != changes.ActionUpdate {
			return nil, apperr.NewConflictError("thuộc tính đang có yêu cầu tạo, xoá hoặc khôi phục chờ duyệt")
		}
		if err := errors.Join(changes.Decode(open.Payload, &payload), changes.Decode(open.Payload, &pending)); err != nil {
			return nil, err
		}
	}
	if pending.CategoryIDs == nil {
		current, err := repo.GetByID(ctx, id)
		if err != nil {
			return nil, err
		}
		if current == nil {
			return nil, apperr.NewNotFoundError("attribute_definition")
		}
		pending.CategoryIDs = &current.CategoryIDs
	}
	payload["category_ids"] = edit(append([]string{}, *pending.CategoryIDs...))
	return payload, nil
}
