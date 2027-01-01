package domain

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestCleanUntrusted(t *testing.T) {
	for in, want := range map[string]string{
		"máy lạnh 12000 btu":       "máy lạnh 12000 btu",
		"gọi 0912345678 nhé":       "gọi [số] nhé",
		"gọi +84 912.345.678":      "gọi [số]",
		"số (091) 234-5678":        "số ([số]",
		"０９１２３４５６７８":               "[số]",
		"mail an.nguyen@gmail.com": "mail [email]",
		"an @ gmail.com":           "[email]",
	} {
		if got := CleanUntrusted(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
	if got := CleanUntrusted(strings.Repeat("ạ", 400)); utf8.RuneCountInString(got) != 300 {
		t.Errorf("length = %d", utf8.RuneCountInString(got))
	}
}
