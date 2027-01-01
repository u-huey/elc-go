package domain

import (
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"strings"
)

const hardBreak = "\\\n"

type Block struct {
	Index    int    `json:"index"`
	Markdown string `json:"markdown"`
	Locked   bool   `json:"locked,omitempty"`
}

type articleNode struct {
	Type    string         `json:"type"`
	Text    string         `json:"text,omitempty"`
	Attrs   map[string]any `json:"attrs,omitempty"`
	Marks   []articleMark  `json:"marks,omitempty"`
	Content []articleNode  `json:"content,omitempty"`
}

type articleMark struct {
	Type  string         `json:"type"`
	Attrs map[string]any `json:"attrs,omitempty"`
}

func ArticleBlocks(raw []byte) []Block {
	var doc articleNode
	if err := json.Unmarshal(raw, &doc); err != nil {
		text := "[nội dung hỏng, không đọc được]"
		_ = json.Unmarshal(raw, &text)
		if strings.TrimSpace(text) == "" {
			return nil
		}
		return []Block{{Markdown: text, Locked: true}}
	}
	var blocks []Block
	for i, node := range doc.Content {
		markdown, lossy := writeMarkdown([]articleNode{node})
		if strings.TrimSpace(markdown) == "" && !lossy {
			continue
		}
		blocks = append(blocks, Block{Index: i, Markdown: markdown, Locked: lossy || !readsBack(markdown)})
	}
	return blocks
}

func writeMarkdown(nodes []articleNode) (markdown string, lossy bool) {
	w := markdownWriter{}
	markdown = strings.Trim(w.blocks(nodes, "\n\n"), "\n")
	return markdown, w.lossy
}

func readsBack(markdown string) bool {
	nodes, err := parseMarkdown(markdown)
	if err != nil {
		return false
	}
	again, lossy := writeMarkdown(nodes)
	return !lossy && again == markdown
}

type markdownWriter struct {
	lossy bool
}

func (w *markdownWriter) block(n articleNode) string {
	switch n.Type {
	case "paragraph":
		w.allowAttrs(n.Attrs, map[string]any{"textAlign": "left"})
		return escapeLineStart(w.inline(n.Content))
	case "heading":
		w.allowAttrs(n.Attrs, map[string]any{"textAlign": "left", "level": n.Attrs["level"]})
		if text := w.oneLine(n.Content); text != "" {
			return strings.Repeat("#", headingLevel(n.Attrs["level"])) + " " + text
		}
		return ""
	case "bulletList":
		return w.list(n, func(int) string { return "- " })
	case "orderedList":
		w.allowAttrs(n.Attrs, map[string]any{"start": float64(listStart(n))})
		return w.list(n, func(i int) string { return fmt.Sprintf("%d. ", listStart(n)+i) })
	case "blockquote":
		return prefixLines(w.blocks(n.Content, "\n\n"), "> ", "> ")
	case "codeBlock":
		return w.codeBlock(n)
	case "horizontalRule":
		return "---"
	case "table":
		return w.table(n)
	case "image":
		return w.image(n)
	case "text", "hardBreak", "contentVariable":
		return w.inline([]articleNode{n})
	}
	w.lossy = true
	if text := w.blocks(n.Content, "\n\n"); text != "" {
		return text
	}
	return "[" + n.Type + "]"
}

func (w *markdownWriter) blocks(nodes []articleNode, separator string) string {
	parts := make([]string, len(nodes))
	for i, node := range nodes {
		parts[i] = w.block(node)
	}
	return strings.Join(parts, separator)
}

func (w *markdownWriter) list(n articleNode, marker func(i int) string) string {
	items := make([]string, len(n.Content))
	for i, item := range n.Content {
		separator := "\n"
		for _, child := range item.Content[min(1, len(item.Content)):] {
			if child.Type != "bulletList" && (child.Type != "orderedList" || listStart(child) != 1) {
				separator = "\n\n"
			}
		}
		first := marker(i)
		items[i] = prefixLines(w.blocks(item.Content, separator), first, strings.Repeat(" ", len(first)))
	}
	return strings.Join(items, "\n")
}

func (w *markdownWriter) codeBlock(n articleNode) string {
	var code strings.Builder
	for _, child := range n.Content {
		code.WriteString(child.Text)
	}
	fence := "```"
	for strings.Contains(code.String(), fence) {
		fence += "`"
	}
	language, _ := n.Attrs["language"].(string)
	return fence + language + "\n" + code.String() + "\n" + fence
}

func (w *markdownWriter) table(n articleNode) string {
	var lines []string
	width := 0
	for i, row := range n.Content {
		cells := make([]string, len(row.Content))
		for j, cell := range row.Content {
			w.allowAttrs(cell.Attrs, map[string]any{"colspan": 1.0, "rowspan": 1.0})
			isHeader := cell.Type == "tableHeader"
			if isHeader != (i == 0) || len(cell.Content) > 1 {
				w.lossy = true
			}
			cells[j] = strings.ReplaceAll(w.cell(cell), "|", `\|`)
		}
		if i > 0 && len(cells) != width {
			w.lossy = true
		}
		width = max(width, len(cells))
		lines = append(lines, "| "+strings.Join(cells, " | ")+" |")
		if i == 0 {
			lines = append(lines, "|"+strings.Repeat(" --- |", len(cells)))
		}
	}
	return strings.Join(lines, "\n")
}

func (w *markdownWriter) cell(cell articleNode) string {
	parts := make([]string, len(cell.Content))
	for i, child := range cell.Content {
		if child.Type == "paragraph" {
			w.allowAttrs(child.Attrs, map[string]any{"textAlign": "left"})
			parts[i] = w.oneLine(child.Content)
			continue
		}
		w.lossy = true
		parts[i] = strings.Join(strings.Fields(w.block(child)), " ")
	}
	return strings.Join(parts, " ")
}

func (w *markdownWriter) image(n articleNode) string {
	w.allowAttrs(n.Attrs, map[string]any{
		"src": n.Attrs["src"], "alt": n.Attrs["alt"], "title": n.Attrs["title"],
		"align": "center", "ratio": "auto", "width": "100%",
	})
	src, _ := n.Attrs["src"].(string)
	alt, _ := n.Attrs["alt"].(string)
	title, _ := n.Attrs["title"].(string)
	if title != "" {
		title = ` "` + strings.ReplaceAll(title, `"`, `\"`) + `"`
	}
	return "![" + escapeInline(alt) + "](" + linkTarget(src) + title + ")"
}

func (w *markdownWriter) oneLine(nodes []articleNode) string {
	text := w.inline(nodes)
	if strings.Contains(text, "\n") {
		w.lossy = true
	}
	return strings.Join(strings.Fields(strings.ReplaceAll(text, hardBreak, " ")), " ")
}

func (w *markdownWriter) inline(nodes []articleNode) string {
	var out strings.Builder
	for _, n := range nodes {
		switch n.Type {
		case "text":
			out.WriteString(w.text(n))
		case "hardBreak":
			out.WriteString(hardBreak)
		case "image":
			out.WriteString(w.image(n))
		case "contentVariable":
			w.lossy = true
			shown, _ := n.Attrs["fallbackText"].(string)
			if shown == "" {
				shown = fmt.Sprintf("{%v}", n.Attrs["metric"])
			}
			out.WriteString(shown)
		default:
			w.lossy = true
			out.WriteString(w.inline(n.Content))
		}
	}
	return out.String()
}

func (w *markdownWriter) text(n articleNode) string {
	core := strings.TrimSpace(n.Text)
	if core == "" {
		return n.Text
	}
	before, after, _ := strings.Cut(n.Text, core)
	marks := map[string]articleMark{}
	for _, mark := range n.Marks {
		marks[mark.Type] = mark
	}
	if _, ok := marks["code"]; ok {
		w.lossy = w.lossy || strings.Contains(core, "`")
		core = "`" + core + "`"
	} else {
		core = escapeInline(core)
	}
	for _, style := range []struct{ mark, wrap string }{{"bold", "**"}, {"italic", "*"}, {"strike", "~~"}} {
		if _, ok := marks[style.mark]; ok {
			core = style.wrap + core + style.wrap
		}
	}
	if link, ok := marks["link"]; ok {
		href, _ := link.Attrs["href"].(string)
		core = "[" + core + "](" + linkTarget(href) + ")"
		w.lossy = w.lossy || !isPlainLink(link.Attrs)
	}
	for name, mark := range marks {
		switch name {
		case "code", "bold", "italic", "strike", "link":
		case "textStyle":
			w.allowAttrs(mark.Attrs, nil)
		default:
			w.lossy = true
		}
	}
	return before + core + after
}

func (w *markdownWriter) allowAttrs(attrs, plain map[string]any) {
	for name, value := range attrs {
		if value != nil && value != "" && fmt.Sprint(value) != fmt.Sprint(plain[name]) {
			w.lossy = true
		}
	}
}

func listStart(n articleNode) int {
	if start, ok := n.Attrs["start"].(float64); ok {
		return int(start)
	}
	return 1
}

var editorLinkAttrs = map[string]any{
	"target": "_blank",
	"rel":    "noopener noreferrer nofollow",
	"class":  "font-medium cursor-pointer",
	"title":  "",
}

func isPlainLink(attrs map[string]any) bool {
	for name, value := range attrs {
		if name == "href" || value == nil {
			continue
		}
		if plain, known := editorLinkAttrs[name]; !known || value != plain {
			return false
		}
	}
	return true
}

func headingLevel(value any) int {
	level, ok := value.(float64)
	if !ok {
		return 2
	}
	return min(max(int(level), 1), 6)
}

func prefixLines(text, first, rest string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		switch {
		case i == 0:
			lines[i] = first + line
		case line != "" || strings.TrimSpace(rest) != "":
			lines[i] = strings.TrimRight(rest+line, " ")
		}
	}
	return strings.Join(lines, "\n")
}

var (
	inlineSyntax    = regexp.MustCompile("[\\\\*`\\[\\]<]|~~")
	lineStartSyntax = regexp.MustCompile(`(?m)^(#{1,6} |[-+] |>|-{3,}|={3,})`)
	numberedLine    = regexp.MustCompile(`(?m)^(\d+)([.)] )`)
)

func escapeInline(text string) string {
	return inlineSyntax.ReplaceAllString(text, `\$0`)
}

func escapeLineStart(text string) string {
	return numberedLine.ReplaceAllString(lineStartSyntax.ReplaceAllString(text, `\$1`), `$1\$2`)
}

func linkTarget(url string) string {
	if strings.ContainsAny(url, " ()<>") {
		return "<" + url + ">"
	}
	return url
}

func sameMarks(a, b []articleMark) bool { return reflect.DeepEqual(a, b) }
