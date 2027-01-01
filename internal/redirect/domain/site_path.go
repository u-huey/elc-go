package domain

import (
	"regexp"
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
	case !utf8.ValidString(path) || strings.ContainsAny(path, `\?#`) || strings.ContainsFunc(path, unicode.IsControl):
		return validationErr(field, `đường dẫn trong website không nhận ?, #, \ hay ký tự điều khiển, kể cả khi viết dạng %`)
	case err != nil || again != path || encodedByte.MatchString(path):
		return validationErr(field, "ký tự % bị mã hoá nhiều lần, gửi đường dẫn đã giải mã")
	case !norm.NFC.IsNormalString(path):
		return validationErr(field, "chữ có dấu phải ở dạng Unicode dựng sẵn (NFC), gõ lại đường dẫn rồi gửi")
	}
	return nil
}
