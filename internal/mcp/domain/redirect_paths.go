package domain

import (
	"net/url"
	"regexp"
	"strings"

	"golang.org/x/text/unicode/norm"

	redirectdomain "github.com/u-huey/elc-go/internal/redirect/domain"
)

var encodedByte = regexp.MustCompile(`%[0-9A-Fa-f]{2}`)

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
	inSite := strings.HasPrefix(stored, "/")
	if again, err := redirectdomain.NormalizeTarget(stored); err != nil || again != stored || inSite && encodedByte.MatchString(stored) {
		return invalid(field + ": ký tự % bị mã hoá nhiều lần, gửi đường dẫn đã giải mã")
	}
	if hasUnsafeURLChar(stored) || inSite && strings.ContainsAny(raw+stored, "?#") {
		return invalid(field + ": đường dẫn trong website không nhận ?, #, \\ hay ký tự điều khiển, kể cả khi viết dạng %")
	}
	if inSite {
		return CheckComposed(field, stored)
	}
	return nil
}

func CheckComposed(field, path string) error {
	if norm.NFC.IsNormalString(path) {
		return nil
	}
	return invalid(field + ": chữ có dấu phải ở dạng Unicode dựng sẵn (NFC), gõ lại đường dẫn rồi gửi")
}
