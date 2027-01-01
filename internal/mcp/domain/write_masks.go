package domain

import (
	"regexp"
	"strings"

	"golang.org/x/text/unicode/norm"
)

var (
	maskTexts     = []string{"[email ẩn]", "[SĐT ẩn]", "[đã che]", "[số]", "[email]"}
	linkNamedMask = regexp.MustCompile(`(^|[^\\])\[(?:số|email)\]\(`)
)

func CheckNoMasks(path string, value any) error {
	switch v := value.(type) {
	case string:
		plain := strings.ReplaceAll(linkNamedMask.ReplaceAllString(norm.NFC.String(v), "$1("), `\`, "")
		for _, mask := range maskTexts {
			if strings.Contains(plain, mask) {
				return invalid(path + ": có chuỗi " + mask + " do server che dữ liệu, gửi lại sẽ ghi đè chữ thật; chỉ gửi phần không bị che")
			}
		}
	case []any:
		for _, item := range v {
			if err := CheckNoMasks(path, item); err != nil {
				return err
			}
		}
	case map[string]any:
		for key, item := range v {
			if err := CheckNoMasks(path+"."+key, item); err != nil {
				return err
			}
		}
	}
	return nil
}
