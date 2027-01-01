package domain_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/u-huey/elc-go/internal/mcp/domain"
)

func TestCompleteImagesKeepsOldWordsAndRefusesForeignFiles(t *testing.T) {
	current := json.RawMessage(`{"images":[{"url":"https://ngoai.example.org/cu.webp","alt":"cũ","caption":"chú thích"}]}`)
	old := map[string]any{"url": "https://ngoai.example.org/cu.webp", "alt": ""}
	own := map[string]any{"url": "https://anh.example.com/moi.webp"}
	if err := domain.CompleteImages([]any{old, own}, current, "https://anh.example.com"); err != nil {
		t.Fatal(err)
	}
	if old["alt"] != "" || old["caption"] != "chú thích" || len(own) != 1 {
		t.Errorf("old = %v, own = %v", old, own)
	}
	for url, base := range map[string]string{
		"https://ngoai.example.org/la.webp":        "https://anh.example.com",
		"http://anh.example.com/a.webp":            "https://anh.example.com",
		"https://anh.example.com@x.example/a.webp": "https://anh.example.com",
		`https://anh.example.com/\a.webp`:          "https://anh.example.com",
		"":                                         "https://anh.example.com",
		"https://anh.example.com/a.webp":           "",
	} {
		if err := domain.CompleteImages([]any{map[string]any{"url": url}}, nil, base); codeOf(err) != "VALIDATION_ERROR" {
			t.Errorf("%q with base %q: %v", url, base, err)
		}
	}
}

func TestCheckNoMasksAtEveryLevel(t *testing.T) {
	for _, mask := range []string{"[email ẩn]", "[SĐT ẩn]", "[đã che]", "[số]", "[email]", `\[email ẩn\]`, "[email â\u0309n]"} {
		for _, value := range []any{"gọi " + mask, []any{"a", mask}, []any{map[string]any{"alt": mask}}} {
			if err := domain.CheckNoMasks("excerpt", value); codeOf(err) != "VALIDATION_ERROR" || !strings.HasPrefix(err.Error(), "excerpt") {
				t.Errorf("%v: %v", value, err)
			}
		}
	}
	for _, text := range []string{"email: a@b.vn, [số lượng] 3", "[email](mailto:a@b.vn)", "gọi [số](tel:0281) hoặc [email](mailto:a@b.vn)"} {
		if err := domain.CheckNoMasks("body", text); err != nil {
			t.Errorf("%s: %v", text, err)
		}
	}
	for _, text := range []string{"[số](tel:0281) và [số]", "[email] (công ty)", `\[email\](a)`, "[email ẩn](mailto:a@b.vn)"} {
		if err := domain.CheckNoMasks("body", text); codeOf(err) != "VALIDATION_ERROR" {
			t.Errorf("%s: %v", text, err)
		}
	}
}
