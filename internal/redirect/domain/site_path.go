package domain

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

var encodedByte = regexp.MustCompile(`%[0-9A-Fa-f]{2}`)

func PathForWrite(raw string) (string, error) {
	path, err := NormalizePath(raw)
	if err != nil {
		return "", err
	}
	return path, CheckStoredPath("from_path", path)
}

func TargetForWrite(raw string) (string, error) {
	target, err := NormalizeTarget(raw)
	if err != nil {
		return "", validationErr("to_path", firstField(err)[0])
	}
	return target, CheckStoredPath("to_path", target)
}

func CheckStoredPath(field, path string) error {
	if !strings.HasPrefix(path, "/") {
		return nil
	}
	again, err := NormalizeTarget(path)
	switch {
	case !utf8.ValidString(path) || strings.ContainsAny(path, `\?#`) || strings.ContainsFunc(path, isInvisible):
		return validationErr(field, `đường dẫn trong website không nhận ?, #, \, ký tự điều khiển hay ký tự vô hình, kể cả khi viết dạng %`)
	case slices.ContainsFunc(strings.Split(path, "/"), isDotSegment):
		return validationErr(field, "đường dẫn không nhận đoạn . hoặc ..")
	case encodedByte.MatchString(path):
		return validationErr(field, "ký tự % bị mã hoá nhiều lần, gửi đường dẫn đã giải mã")
	case err != nil || again != path:
		return validationErr(field, "đường dẫn chưa ở dạng chuẩn: bỏ / thừa và khoảng trắng")
	case !norm.NFC.IsNormalString(path):
		return validationErr(field, "chữ có dấu phải ở dạng Unicode dựng sẵn (NFC), gõ lại đường dẫn rồi gửi")
	}
	return nil
}

func isInvisible(r rune) bool { return unicode.In(r, unicode.Cc, unicode.Cf, unicode.Z) }

func isDotSegment(segment string) bool { return segment == "." || segment == ".." }
