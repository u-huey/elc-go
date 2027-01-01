package domain

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/text/unicode/norm"
)

var (
	maskTexts     = []string{"[email ẩn]", "[SĐT ẩn]", "[đã che]", "[số]", "[email]"}
	linkNamedMask = regexp.MustCompile(`(^|[^\\])\[(?:số|email)\]\(`)
)

func CheckMaskedBlocks(body json.RawMessage, edits []BodyEdit) error {
	for _, block := range ArticleBlocks(body) {
		if MaskEmails(block.Markdown) == block.Markdown {
			continue
		}
		touches := func(edit BodyEdit) bool { return edit.Index == block.Index && edit.Op != InsertAfter }
		if slices.ContainsFunc(edits, touches) {
			return fmt.Errorf("khối %d có email đã che trong yêu cầu, chỉ sửa được trên trang quản trị", block.Index)
		}
	}
	return nil
}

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
