package domain

import (
	"testing"
	"time"
)

func TestWritesKeepOneSpellingOfAPath(t *testing.T) {
	for raw, want := range map[string]string{
		"/a?x=1#y":                        "/a",
		"https://dienmayelc.com.vn/a?x=1": "/a",
		"/x-%61":                          "/x-a",
		"/giam-100%25":                    "/giam-100%",
		"/m%C3%A1y":                       "/m\u00e1y",
		"/x-%2561":                        "",
		"/100%25/x-%2561":                 "",
		"/a%3Fx":                          "",
		"/a%23x":                          "",
		`/a\b`:                            "",
		"/a%5Cb":                          "",
		"/a%00":                           "",
		"/a%FF":                           "",
		"/ma\u0301y":                      "",
		"/ma%CC%81y":                      "",
		"/a/../b":                         "",
		"/a/%2E/b":                        "",
		"/..":                             "",
		"/a..b/.c":                        "/a..b/.c",
		"/a\u200bb":                       "",
		"/a\u202eb":                       "",
		"/a%E2%80%A8b":                    "",
	} {
		created, err := NewRedirect(raw, "/dich", "", SourceManual)
		if (err == nil) != (want != "") || err == nil && created.FromPath() != want {
			t.Errorf("from %q: %+v, %v", raw, created, err)
		}
		edited := RehydrateRedirect("1", "/nguon", "/dich", true, SourceManual, "", time.Time{}, time.Time{})
		err = edited.Retarget(raw)
		if (err == nil) != (want != "") || err == nil && edited.ToPath() != want {
			t.Errorf("to %q: %s, %v", raw, edited.ToPath(), err)
		}
	}
	const outside = "https://example.com/ma\u0301y?a=%2561#b"
	if r, err := NewRedirect("/a", outside, "", SourceManual); err != nil || r.ToPath() != outside {
		t.Errorf("outside link: %+v, %v", r, err)
	}
}
