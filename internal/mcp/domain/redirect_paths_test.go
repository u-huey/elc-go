package domain_test

import (
	"testing"

	"github.com/u-huey/elc-go/internal/mcp/domain"
)

func TestRedirectPathsAreCheckedBeforeTheyAreCut(t *testing.T) {
	for raw, want := range map[string][2]bool{
		"/dich-vu/cu":                     {true, true},
		"/máy-lạnh":                       {true, true},
		"https://example.com/a?x=1#y":     {false, true},
		"https://dienmayelc.com.vn/a":     {false, true},
		"https://dienmayelc.com.vn/a?x=1": {},
		"/a?x=1":                          {},
		"/a#y":                            {},
		"/a%3Fx":                          {},
		`/\evil.com`:                      {},
		"/%5Cevil.com":                    {},
		"/a%00":                           {},
		"/a\n":                            {},
		"//evil.com":                      {},
		"http://example.com":              {},
		"mailto:a@example.com":            {},
		"javascript:alert(1)":             {},
		"#a":                              {},
		" /a":                             {},
		"":                                {},
	} {
		if got := domain.CheckRedirectFrom(raw) == nil; got != want[0] {
			t.Errorf("from %q: accepted = %v", raw, got)
		}
		if got := domain.CheckRedirectTo(raw) == nil; got != want[1] {
			t.Errorf("to %q: accepted = %v", raw, got)
		}
	}
}
