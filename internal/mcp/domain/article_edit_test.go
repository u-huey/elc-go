package domain

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

const imageBase = "https://img.elc.test"

func sameJSON(t *testing.T, name string, got []byte, want string) {
	t.Helper()
	var g, w any
	if json.Unmarshal(got, &g) != nil || json.Unmarshal([]byte(want), &w) != nil || !reflect.DeepEqual(g, w) {
		t.Errorf("%s:\n got %s\nwant %s", name, got, want)
	}
}

func TestBodyEditsKeepsOtherBlocks(t *testing.T) {
	video := `{"type":"video","attrs":{"id":12345678901234567890,"rate":1.50,"html":"<b>&"}}`
	plain := `{"type":"paragraph","attrs":{"textAlign":null},"content":[{"text":"giữ","type":"text","marks":[{"type":"textStyle","attrs":{"color":null}}]}]}`
	old := paragraph(words("cũ", ""))
	raw := `{"type":"doc","version":7,"content":[` + video + "," + plain + "," + old + "," + old + `]}`

	got, err := ApplyBodyEdits([]byte(raw), []BodyEdit{
		{Op: DeleteBlock, Index: 3},
		{Op: ReplaceBlock, Index: 2, Markdown: "mới\n\n---"},
		{Op: ReplaceBlock, Index: 1, Markdown: "giữ"},
		{Op: InsertAfter, Index: -1, Markdown: "đầu"},
		{Op: InsertAfter, Index: 3, Markdown: "cuối"},
	}, imageBase)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(got, []byte(video+","+plain)) {
		t.Errorf("untouched blocks changed: %s", got)
	}
	added := func(s string) string { return `{"type":"paragraph","content":[{"type":"text","text":"` + s + `"}]}` }
	sameJSON(t, "edited", got, `{"type":"doc","version":7,"content":[`+
		strings.Join([]string{added("đầu"), video, plain, added("mới"), `{"type":"horizontalRule"}`, added("cuối")}, ",")+`]}`)
}

func TestBodyEditsStartsEmptyBody(t *testing.T) {
	for _, raw := range []string{``, `null`, `{}`, `{"type":"doc","content":[]}`} {
		got, err := ApplyBodyEdits([]byte(raw), []BodyEdit{{InsertAfter, -1, "![Máy](https://img.elc.test/a.webp)"}}, imageBase)
		if err != nil {
			t.Errorf("%s: %v", raw, err)
			continue
		}
		sameJSON(t, raw, got, `{"type":"doc","content":[{"type":"image","attrs":{"src":"https://img.elc.test/a.webp","alt":"Máy"}}]}`)
	}
}

func TestBodyEditsRefusesEdits(t *testing.T) {
	doc := document(paragraph(words("a", "")) + `,{"type":"video"},` + paragraph(words("Lưu ý:", `{"type":"bold"}`)+","+words("liền", "")))
	for name, edits := range map[string][]BodyEdit{
		"replace locked":     {{ReplaceBlock, 1, "b"}},
		"delete locked":      {{DeleteBlock, 1, ""}},
		"unreadable marks":   {{ReplaceBlock, 2, "b"}},
		"past the end":       {{ReplaceBlock, 3, "b"}},
		"insert too far":     {{InsertAfter, 3, "b"}},
		"negative":           {{DeleteBlock, -1, ""}},
		"same block twice":   {{ReplaceBlock, 0, "b"}, {DeleteBlock, 0, ""}},
		"insert twice":       {{InsertAfter, 0, "b"}, {InsertAfter, 0, "c"}},
		"unknown op":         {{"move", 0, ""}},
		"replace by nothing": {{ReplaceBlock, 0, " "}},
	} {
		if got, err := ApplyBodyEdits(doc, edits, imageBase); err == nil {
			t.Errorf("%s: accepted %s", name, got)
		}
	}
	if _, err := ApplyBodyEdits(document(paragraph(words("a", ""))), []BodyEdit{{DeleteBlock, 0, ""}}, imageBase); err == nil {
		t.Error("emptied the article")
	}
	for _, raw := range []string{`{`, `"bài cũ"`, `{"type":"doc","content":[{"type":"text","text":5}]}`} {
		if _, err := ApplyBodyEdits([]byte(raw), []BodyEdit{{InsertAfter, -1, "a"}}, imageBase); err == nil {
			t.Errorf("edited broken body %q", raw)
		}
	}
}

func TestBodyEditsRefusesMarkdown(t *testing.T) {
	for name, markdown := range map[string]string{
		"heading 1":           "# a",
		"heading 4":           "#### a",
		"bold heading":        "## **a**",
		"link in heading 2":   "## [a](/b)",
		"bold code":           "**`a`**",
		"javascript":          "[a](javascript:alert(1))",
		"encoded javascript":  "[a](javascript&colon;alert(1))",
		"javascript autolink": "<javascript:alert(1)>",
		"data link":           "[a](data:text/html,x)",
		"protocol relative":   "[a](//evil.test)",
		"backslash host":      `[a](</\\evil.test>)`,
		"relative link":       "[a](b)",
		"C1 in link":          "[a](/b\u0085c)",
		"C0 in link":          "[a](</b\u0001c>)",
		"C1 in image":         "![a](https://img.elc.test/a\u0085.webp)",
		"C1 in mailto":        "[a](mailto:a\u009f@b.test)",
		"empty link":          "[a]()",
		"foreign image":       "![a](https://evil.test/a.webp)",
		"lookalike host":      "![a](https://img.elc.test.evil.test/a.webp)",
		"user in host":        "![a](https://img.elc.test@evil.test/a.webp)",
		"plain http image":    "![a](http://img.elc.test/a.webp)",
		"relative image":      "![a](/a.webp)",
		"nested bad link":     "> - [a](javascript:x)",
	} {
		if got, err := BodyFromMarkdown(markdown, imageBase); err == nil {
			t.Errorf("%s: accepted %s", name, got)
		}
	}
	if _, err := BodyFromMarkdown("![a](https://img.elc.test/a.webp)", ""); err == nil {
		t.Error("accepted an image without a configured image host")
	}
	for _, href := range []string{"https://a.test/x?y=1&z=2", "http://a.test", "mailto:a@b.test", "tel:19001234", "/may-lanh#gia", "#gia"} {
		got, err := BodyFromMarkdown("[a]("+href+")", imageBase)
		if err != nil {
			t.Errorf("%s: %v", href, err)
			continue
		}
		sameJSON(t, href, got, string(document(`{"type":"paragraph","content":[{"type":"text","text":"a","marks":[{"type":"link","attrs":{"href":"`+href+`"}}]}]}`)))
	}
}

func TestBodyEditsKeepKnownLinksAndImages(t *testing.T) {
	link := `{"type":"link","attrs":{"href":"/may-lanh","target":null,"rel":null,"class":null}}`
	doc := document(paragraph(words("máy", link)) + `,{"type":"image","attrs":{"src":"https://cu.test/a.webp","alt":"cũ"}}`)
	got, err := ApplyBodyEdits(doc, []BodyEdit{
		{ReplaceBlock, 0, "[máy lạnh](/may-lanh)"},
		{ReplaceBlock, 1, "![mới](https://cu.test/a.webp)"},
	}, imageBase)
	if err != nil {
		t.Fatal(err)
	}
	sameJSON(t, "known", got, string(document(paragraph(words("máy lạnh", link))+`,{"type":"image","attrs":{"src":"https://cu.test/a.webp","alt":"mới"}}`)))
}

func TestBodyEditsPreferLinkOfSameBlock(t *testing.T) {
	linked := func(text, attrs string) string {
		return paragraph(words(text, `{"type":"link","attrs":{"href":"/may-lanh",`+attrs+`}}`))
	}
	const sameTab = `"target":null,"rel":null,"class":null`
	const newTab = `"target":"_blank","rel":"noopener noreferrer nofollow","class":"font-medium cursor-pointer"`
	edits := []BodyEdit{
		{ReplaceBlock, 0, "[mới](/may-lanh)"},
		{ReplaceBlock, 1, "[mới](/may-lanh)"},
	}
	got, err := ApplyBodyEdits(document(linked("a", sameTab)+","+linked("b", newTab)), edits, imageBase)
	if err != nil {
		t.Fatal(err)
	}
	sameJSON(t, "same block", got, string(document(linked("mới", sameTab)+","+linked("mới", newTab))))
}

func TestBodyEditsDoNotCopyLockedLink(t *testing.T) {
	old := paragraph(words("cũ", `{"type":"link","attrs":{"href":"/may-lanh","class":"x"}}`))
	got, err := ApplyBodyEdits(document(old), []BodyEdit{{InsertAfter, 0, "[mới](/may-lanh)"}}, imageBase)
	if err != nil {
		t.Fatal(err)
	}
	sameJSON(t, "locked link", got, string(document(old+","+paragraph(`{"type":"text","text":"mới","marks":[{"type":"link","attrs":{"href":"/may-lanh"}}]}`))))
}
