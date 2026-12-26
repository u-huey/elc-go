package application

import (
	"context"

	"github.com/u-huey/elc-go/internal/faq/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
)

func ReorderFAQs(ctx context.Context, repo domain.FAQRepository, current []*domain.FAQ, ids []string) error {
	byID := map[string]*domain.FAQ{}
	for _, faq := range current {
		byID[faq.ID()] = faq
	}
	invalid := func(message string) error {
		return apperr.NewValidationError(message, nil)
	}
	if len(ids) != len(current) {
		return invalid("danh sách câu hỏi đã đổi, tải lại rồi sắp xếp lại")
	}
	moved := false
	for index, id := range ids {
		faq, ok := byID[id]
		if !ok {
			return invalid("danh sách câu hỏi đã đổi, tải lại rồi sắp xếp lại")
		}
		delete(byID, id)
		moved = moved || current[index].ID() != id
		if faq.OrderIndex() == index {
			continue
		}
		faq.Reorder(index)
		if _, err := repo.Update(ctx, faq); err != nil {
			return err
		}
	}
	if !moved {
		return invalid("thứ tự không đổi")
	}
	return nil
}
