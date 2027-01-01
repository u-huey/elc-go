package domain

import (
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestMaskPersonal(t *testing.T) {
	for text, want := range map[string]string{
		"gọi 0901234567 nhé":         "gọi [đã che] nhé",
		"gọi +84 901.234.567":        "gọi [đã che]",
		"gọi 09 01 - 23 (45) 67 nhé": "gọi [đã che] nhé",
		"mail a.b@gmail.com nhé":     "mail [đã che] nhé",
		"mail a @ gmail.com":         "mail [đã che]",
		"5 sao, lắp 2 máy 12000 BTU": "5 sao, lắp 2 máy 12000 BTU",
		"giá 9.500.000 đồng":         "giá 9.500.000 đồng",
	} {
		if got := MaskPersonal(text); got != want {
			t.Errorf("%q: got %q, want %q", text, got, want)
		}
	}
}

func TestOutgoingMasksBeforeCuttingAndDropsEmpty(t *testing.T) {
	straddling := strings.Repeat("a ", 147) + "0901234567"
	got := Outgoing(map[string]any{
		"name": "Máy 0901234567", "blank": " ", "missing": nil, "list": []any{}, "nested": map[string]any{"x": ""},
		"zero": 0.0, "off": false, "untrusted_comment": straddling,
	})
	comment, _ := got["untrusted_comment"].(string)
	if strings.Contains(comment, "0901") || utf8.RuneCountInString(comment) > 300 {
		t.Errorf("comment = %q", comment)
	}
	delete(got, "untrusted_comment")
	if want := map[string]any{"name": "Máy 0901234567", "zero": 0.0, "off": false}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
