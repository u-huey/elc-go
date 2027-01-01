package domain

import (
	"fmt"
	"reflect"
	"testing"
)

func document(nodes string) []byte { return []byte(`{"type":"doc","content":[` + nodes + `]}`) }

func paragraph(content string) string { return `{"type":"paragraph","content":[` + content + `]}` }

func words(text, marks string) string {
	return fmt.Sprintf(`{"type":"text","text":%q,"marks":[%s]}`, text, marks)
}

func cell(kind, text, attrs string) string {
	return `{"type":"` + kind + `","attrs":{` + attrs + `},"content":[` + paragraph(words(text, "")) + `]}`
}

func TestArticleBlockMarkdown(t *testing.T) {
	item := func(content string) string { return `{"type":"listItem","content":[` + content + `]}` }
	a, b := paragraph(words("a", "")), paragraph(words("b", ""))
	const link = `{"type":"link","attrs":{"href":"/san-pham","target":"_blank","rel":"noopener noreferrer nofollow","class":"font-medium cursor-pointer","title":null}}`
	linked := func(attrs string) string {
		return paragraph(words("xem", `{"type":"link","attrs":{"href":"/a",`+attrs+`}}`))
	}
	numbered := func(attrs string) string {
		return `{"type":"orderedList","attrs":{` + attrs + `},"content":[` + item(a) + `]}`
	}
	for name, c := range map[string]struct {
		node, want string
		locked     bool
	}{
		"heading":        {`{"type":"heading","attrs":{"level":3},"content":[` + words("Mục", "") + `]}`, "### Mục", false},
		"old heading":    {`{"type":"heading","content":[` + words("Mục", "") + `]}`, "## Mục", false},
		"marks":          {paragraph(words("đậm ", `{"type":"bold"}`) + "," + words("nghiêng", `{"type":"italic"}`)), "**đậm** *nghiêng*", false},
		"bold link":      {paragraph(words("xem", `{"type":"bold"},`+link)), "[**xem**](/san-pham)", false},
		"escaped":        {paragraph(words("3*4 [x] <b>", "")), `3\*4 \[x\] \<b>`, false},
		"not a list":     {paragraph(words("1. Giới thiệu", "")), `1\. Giới thiệu`, false},
		"line break":     {paragraph(words("a", "") + `,{"type":"hardBreak"},` + words("b", "")), "a\\\nb", false},
		"plain style":    {paragraph(words("a", `{"type":"textStyle","attrs":{"color":null}}`)), "a", false},
		"default align":  {`{"type":"paragraph","attrs":{"textAlign":null},"content":[` + words("a", "") + `]}`, "a", false},
		"nested list":    {`{"type":"bulletList","content":[` + item(a+`,{"type":"orderedList","attrs":{"start":3},"content":[`+item(b)+`]}`) + `]}`, "- a\n\n  3. b", false},
		"long item":      {`{"type":"orderedList","content":[` + item(a+","+b) + `]}`, "1. a\n\n   b", false},
		"quote":          {`{"type":"blockquote","content":[` + a + "," + b + `]}`, "> a\n>\n> b", false},
		"code":           {`{"type":"codeBlock","attrs":{"language":"go"},"content":[` + words("a*b", "") + `]}`, "```go\na*b\n```", false},
		"rule":           {`{"type":"horizontalRule"}`, "---", false},
		"image":          {`{"type":"image","attrs":{"src":"/a b.webp","alt":"Máy","title":"Chú thích","align":"center","width":"100%"}}`, `![Máy](</a b.webp> "Chú thích")`, false},
		"table":          {`{"type":"table","content":[{"type":"tableRow","content":[` + cell("tableHeader", "A", "") + `]},{"type":"tableRow","content":[` + cell("tableCell", "1|2", `"colspan":1`) + `]}]}`, "| A |\n| --- |\n| 1\\|2 |", false},
		"merged cell":    {`{"type":"table","content":[{"type":"tableRow","content":[` + cell("tableHeader", "A", `"colspan":2`) + `]}]}`, "| A |\n| --- |", true},
		"no header":      {`{"type":"table","content":[{"type":"tableRow","content":[` + cell("tableCell", "A", "") + `]}]}`, "| A |\n| --- |", true},
		"underline":      {paragraph(words("a", `{"type":"underline"}`)), "a", true},
		"colour":         {paragraph(words("a", `{"type":"textStyle","attrs":{"color":"red"}}`)), "a", true},
		"centred":        {`{"type":"paragraph","attrs":{"textAlign":"center"},"content":[` + words("a", "") + `]}`, "a", true},
		"resized image":  {`{"type":"image","attrs":{"src":"/a.webp","width":300}}`, "![](/a.webp)", true},
		"live number":    {paragraph(`{"type":"contentVariable","attrs":{"metric":"count","fallbackText":"120"}}`), "120", true},
		"bare link":      {linked(`"target":null,"rel":null,"class":null,"title":""`), "[xem](/a)", false},
		"link class":     {linked(`"class":"x"`), "[xem](/a)", true},
		"empty class":    {linked(`"class":""`), "[xem](/a)", true},
		"link rel":       {linked(`"rel":"noopener"`), "[xem](/a)", true},
		"link target":    {linked(`"target":"_self"`), "[xem](/a)", true},
		"link title":     {linked(`"title":"Giá"`), "[xem](/a)", true},
		"link extra":     {linked(`"id":"x"`), "[xem](/a)", true},
		"plain numbers":  {numbered(`"start":2,"type":null`), "2. a", false},
		"letter numbers": {numbered(`"start":1,"type":"a"`), "1. a", true},
		"extra numbers":  {numbered(`"reversed":true`), "1. a", true},
		"text start":     {numbered(`"start":"3"`), "1. a", true},
		"touching bold":  {paragraph(words("a:", `{"type":"bold"}`) + "," + words("b", "")), `**a:**b`, true},
		"unknown node":   {`{"type":"video","attrs":{"src":"x"}}`, "[video]", true},
		"unknown holder": {`{"type":"callout","content":[` + a + `]}`, "a", true},
	} {
		want := []Block{{Markdown: c.want, Locked: c.locked}}
		if got := ArticleBlocks(document(c.node)); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %+v, want %+v", name, got, want)
		}
	}
}

func TestArticleBlocksKeepPosition(t *testing.T) {
	got := ArticleBlocks(document(paragraph("") + "," + paragraph(words("a", ""))))
	if want := []Block{{Index: 1, Markdown: "a"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestArticleBlocksOfOddInput(t *testing.T) {
	for raw, want := range map[string][]Block{
		``:         {{Markdown: "[nội dung hỏng, không đọc được]", Locked: true}},
		`null`:     nil,
		`{}`:       nil,
		`""`:       nil,
		`"bài cũ"`: {{Markdown: "bài cũ", Locked: true}},
		`{"type":"doc","content":[{"type":"text","text":5}]}`: {{Markdown: "[nội dung hỏng, không đọc được]", Locked: true}},
	} {
		if got := ArticleBlocks([]byte(raw)); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %+v, want %+v", raw, got, want)
		}
	}
}
