package domain

import (
	"net/url"
	"strings"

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
	if again, err := redirectdomain.NormalizeTarget(stored); err != nil || again != stored {
		return invalid(field + ": ký tự % bị mã hoá nhiều lần, gửi đường dẫn đã giải mã")
	}
	inSite := strings.HasPrefix(stored, "/")
	if hasUnsafeURLChar(stored) || inSite && strings.ContainsAny(raw+stored, "?#") {
		return invalid(field + ": đường dẫn trong website không nhận ?, #, \\ hay ký tự điều khiển, kể cả khi viết dạng %")
	}
	return nil
}
