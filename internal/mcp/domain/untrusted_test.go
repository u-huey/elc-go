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
		"máy lạnh 12000 18000":     "máy lạnh 12000 18000",
		"12.000 18.000 24.000 btu": "12.000 18.000 24.000 btu",
		"9000btu 12000btu":         "9000btu 12000btu",
		"48000 0909 100 000":       "[số]",
		"9000 912345678":           "[số]",
		"028 3812 3400":            "[số]",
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
