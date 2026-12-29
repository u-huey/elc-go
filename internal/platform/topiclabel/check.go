package topiclabel

import (
	"context"
	"slices"
	"strings"

	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
)

const Field = "topic_labels"

func Check(ctx context.Context, q db.Querier, list []string) error {
	if len(list) == 0 {
		return nil
	}
	known, err := Options(ctx, q)
	if err != nil {
		return err
	}
	return validate(list, known)
}

func CheckOwn(list []string) error {
	for _, label := range list {
		if strings.HasPrefix(label, categoryPrefix) || strings.HasPrefix(label, brandPrefix) {
			return invalid("nhãn " + label + " suy ra từ danh mục và hãng của sản phẩm, không gán tay")
		}
	}
	return nil
}

func validate(list []string, known []Option) error {
	topics := 0
	for i, label := range list {
		if !slices.ContainsFunc(known, func(o Option) bool { return o.Value == label }) {
			return invalid("nhãn không có trong danh sách: " + label)
		}
		if slices.Contains(list[:i], label) {
			return invalid("nhãn bị lặp: " + label)
		}
		if strings.HasPrefix(label, topicPrefix) {
			topics++
		}
	}
	if topics > 1 {
		return invalid("chỉ chọn một chủ đề")
	}
	return nil
}

func invalid(message string) error {
	return apperr.NewValidationError("validation failed", map[string][]string{Field: {message}})
}
