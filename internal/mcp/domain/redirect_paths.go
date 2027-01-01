package domain

import (
	"errors"
	"net/url"
	"strings"

	"github.com/u-huey/elc-go/internal/platform/apperr"
	redirectdomain "github.com/u-huey/elc-go/internal/redirect/domain"
)

func CheckRedirectFrom(raw string) error {
	if !strings.HasPrefix(raw, "/") {
		return invalid("from_path: phải là đường dẫn trong website, bắt đầu bằng /")
	}
	return checkRedirectPath("from_path", raw)
}

func CheckRedirectTo(raw string) error {
	link, err := url.Parse(raw)
	if err != nil || !strings.HasPrefix(raw, "/") && link.Scheme != "https" {
		return invalid("to_path: phải là đường dẫn trong website bắt đầu bằng /, hoặc link https")
	}
	return checkRedirectPath("to_path", raw)
}

func checkRedirectPath(field, raw string) error {
	if !isAllowedLink(raw) {
		return invalid(field + ": có ký tự hoặc dạng link không dùng được")
	}
	stored, err := redirectdomain.NormalizeTarget(raw)
	if err != nil {
		return invalid(field + ": không đọc được, kiểm lại khoảng trắng và ký tự lạ")
	}
	if strings.HasPrefix(stored, "/") && strings.ContainsAny(raw, "?#") {
		return invalid(field + ": đường dẫn trong website không nhận ? hay #")
	}
	return CheckStoredPath(field, stored)
}

func CheckStoredPath(field, path string) error {
	var refused *apperr.AppError
	if errors.As(redirectdomain.CheckStoredPath(field, path), &refused) {
		return invalid(field + ": " + refused.Fields[field][0])
	}
	return nil
}
