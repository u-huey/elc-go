package domain

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestArticleRoundTrip(t *testing.T) {
	text := func(s string) string { return `{"type":"text","text":` + s + `}` }
	marked := func(s, marks string) string { return `{"type":"text","text":"` + s + `","marks":[` + marks + `]}` }
	par := func(s string) string { return paragraph(text(s)) }
	item := func(s string) string { return `{"type":"listItem","content":[` + s + `]}` }
	row := func(kind, a, b string) string {
		return `{"type":"tableRow","content":[{"type":"` + kind + `","content":[` + a + `]},{"type":"` + kind + `","content":[` + b + `]}]}`
	}
	const bold, italic, strike, code = `{"type":"bold"}`, `{"type":"italic"}`, `{"type":"strike"}`, `{"type":"code"}`
	const link = `{"type":"link","attrs":{"href":"/may-lanh"}}`
	for name, node := range map[string]string{
		"marks":          paragraph(marked("đậm", bold) + "," + text(`" rồi "`) + "," + marked("cả hai", bold+","+italic) + "," + text(`" "`) + "," + marked("bỏ", strike) + "," + text(`" "`) + "," + marked("a*b_c", code)),
		"link":           paragraph(text(`"xem "`) + "," + marked("máy lạnh", link)),
		"special text":   par(`"3*4 [x] <b> a\\b 12~18m² 20~30m² R&D"`),
		"looks like":     paragraph(text(`"1. Giới thiệu"`) + `,{"type":"hardBreak"},` + text(`"- gạch"`) + `,{"type":"hardBreak"},` + text(`"# thăng"`)),
		"heading 2":      `{"type":"heading","attrs":{"level":2},"content":[` + text(`"Mục"`) + `]}`,
		"heading 3 link": `{"type":"heading","attrs":{"level":3},"content":[` + marked("Mục", link) + `]}`,
		"lists": `{"type":"bulletList","content":[` + item(par(`"a"`)+`,{"type":"orderedList","attrs":{"start":3},"content":[`+item(par(`"b"`))+","+item(par(`"c"`)+","+par(`"d"`))+`]}`) + "," +
			item(par(`"e"`)) + `]}`,
		"quote":      `{"type":"blockquote","content":[` + par(`"a"`) + `,{"type":"bulletList","content":[` + item(par(`"b"`)) + `]}]}`,
		"code block": `{"type":"codeBlock","attrs":{"language":"go"},"content":[` + text("\"a := `x`\\n\\n```\\n  <b>\"") + `]}`,
		"rule":       `{"type":"horizontalRule"}`,
		"image":      `{"type":"image","attrs":{"src":"https://cu.test/a (1).webp","alt":"Máy [1]","title":"Chú \"thích\""}}`,
		"table":      `{"type":"table","content":[` + row("tableHeader", par(`"A"`), par(`"B"`)) + "," + row("tableCell", par(`"1|2"`), `{"type":"paragraph"}`) + `]}`,
	} {
		blocks := ArticleBlocks(document(node))
		if len(blocks) != 1 || blocks[0].Locked {
			t.Errorf("%s: blocks %+v", name, blocks)
			continue
		}
		var want articleNode
		if err := json.Unmarshal([]byte(node), &want); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got, err := parseMarkdown(blocks[0].Markdown); err != nil || !reflect.DeepEqual(got, []articleNode{want}) {
			t.Errorf("%s: %q\n got %+v, %v\nwant %+v", name, blocks[0].Markdown, got, err, want)
		}
	}
}

func TestParseMarkdownRefuses(t *testing.T) {
	for name, markdown := range map[string]string{
		"html block":          "<script>x</script>",
		"inline html":         "a <b>b</b>",
		"stray bold":          "**Lưu ý:**liền",
		"image in text":       "a ![a](/a.webp)",
		"image in link":       "[![a](/a.webp)](/b)",
		"list starts heading": "- ## a",
		"extra table cell":    "| a | b |\n| --- | --- |\n| 1 | 2 | 3 |",
		"huge table":          strings.Repeat("|a", 200) + "\n" + strings.Repeat("|-", 200) + strings.Repeat("\n|a", 200),
		"centred table":       "| a |\n| :-: |\n| 1 |",
	} {
		if got, err := parseMarkdown(markdown); err == nil {
			t.Errorf("%s: accepted %+v", name, got)
		}
	}
}
