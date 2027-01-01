package domain

import (
	"bytes"
	"errors"
	"fmt"
	"html"
	"regexp"
	"slices"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	extast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

var (
	errHTML        = errors.New("không nhận HTML, chỉ nhận Markdown; dấu < trong chữ viết là \\<")
	errInlineImage = errors.New("ảnh phải đứng riêng một đoạn, không chung dòng với chữ, không nằm trong liên kết hay bảng")
	errListItem    = errors.New("mỗi mục danh sách phải bắt đầu bằng một dòng chữ")
	errStrayMarks  = errors.New("còn dấu ** hoặc ~~ không thành cặp; đặt dấu cách ngoài cặp dấu, hoặc viết \\* và \\~ nếu là chữ thường")
	errTableAlign  = errors.New("bảng không nhận căn giữa hoặc căn phải")
	errTableSize   = errors.New("bảng quá lớn, hãy chia thành nhiều bảng hoặc nhiều lần sửa")
	errTableCells  = errors.New("có hàng trong bảng nhiều ô hơn hàng đầu; dấu | trong chữ viết là \\|")
)

var markdownParser = goldmark.New(
	goldmark.WithExtensions(extension.Table),
	goldmark.WithParserOptions(parser.WithInlineParsers(util.Prioritized(doubleTilde{extension.NewStrikethroughParser()}, 500))),
).Parser()

var editorMarkOrder = []string{"link", "bold", "code", "italic", "strike"}

type doubleTilde struct{ parser.InlineParser }

func (p doubleTilde) Parse(parent ast.Node, block text.Reader, pc parser.Context) ast.Node {
	if line, _ := block.PeekLine(); !bytes.HasPrefix(line, []byte("~~")) {
		return nil
	}
	return p.InlineParser.Parse(parent, block, pc)
}

const maxTableCells = 20_000

func maxCells(markdown string) int {
	widest, lines := 0, 0
	for line := range strings.Lines(markdown) {
		widest = max(widest, strings.Count(line, "|"))
		lines++
	}
	return widest * lines
}

func parseMarkdown(markdown string) ([]articleNode, error) {
	if maxCells(markdown) > maxTableCells {
		return nil, errTableSize
	}
	r := markdownReader{source: []byte(markdown)}
	return r.blocks(markdownParser.Parse(text.NewReader(r.source)))
}

type markdownReader struct {
	source []byte
}

func (r markdownReader) blocks(parent ast.Node) ([]articleNode, error) {
	return eachChild(parent, r.block)
}

func (r markdownReader) block(n ast.Node) (articleNode, error) {
	switch n := n.(type) {
	case *ast.Paragraph, *ast.TextBlock:
		if image, ok := n.FirstChild().(*ast.Image); ok && n.ChildCount() == 1 {
			return r.image(image), nil
		}
		return r.inlineBlock("paragraph", nil, n)
	case *ast.Heading:
		return r.inlineBlock("heading", map[string]any{"level": float64(n.Level)}, n)
	case *ast.List:
		items, err := eachChild(n, r.listItem)
		if !n.IsOrdered() {
			return articleNode{Type: "bulletList", Content: items}, err
		}
		return articleNode{Type: "orderedList", Attrs: map[string]any{"start": float64(n.Start)}, Content: items}, err
	case *ast.Blockquote:
		content, err := r.blocks(n)
		return articleNode{Type: "blockquote", Content: orEmptyParagraph(content)}, err
	case *ast.FencedCodeBlock:
		return r.codeBlock(n, string(n.Language(r.source))), nil
	case *ast.CodeBlock:
		return r.codeBlock(n, ""), nil
	case *ast.ThematicBreak:
		return articleNode{Type: "horizontalRule"}, nil
	case *extast.Table:
		return r.table(n)
	case *ast.HTMLBlock:
		return articleNode{}, errHTML
	}
	return articleNode{}, fmt.Errorf("không hỗ trợ cú pháp %s", n.Kind())
}

func (r markdownReader) inlineBlock(kind string, attrs map[string]any, n ast.Node) (articleNode, error) {
	content, err := r.inline(n, nil)
	return articleNode{Type: kind, Attrs: attrs, Content: content}, err
}

func (r markdownReader) listItem(n ast.Node) (articleNode, error) {
	content, err := r.blocks(n)
	content = orEmptyParagraph(content)
	if err == nil && content[0].Type != "paragraph" {
		err = errListItem
	}
	return articleNode{Type: "listItem", Content: content}, err
}

func (r markdownReader) codeBlock(n ast.Node, language string) articleNode {
	block := articleNode{Type: "codeBlock"}
	if language != "" {
		block.Attrs = map[string]any{"language": language}
	}
	if code := strings.TrimSuffix(string(n.Lines().Value(r.source)), "\n"); code != "" {
		block.Content = []articleNode{{Type: "text", Text: code}}
	}
	return block
}

func (r markdownReader) table(n *extast.Table) (articleNode, error) {
	if slices.Contains(n.Alignments, extast.AlignCenter) || slices.Contains(n.Alignments, extast.AlignRight) {
		return articleNode{}, errTableAlign
	}
	rows, err := eachChild(n, func(row ast.Node) (articleNode, error) {
		if r.writtenCells(row) > len(n.Alignments) {
			return articleNode{}, errTableCells
		}
		kind := "tableCell"
		if row.Kind() == extast.KindTableHeader {
			kind = "tableHeader"
		}
		cells, err := eachChild(row, func(cell ast.Node) (articleNode, error) {
			paragraph, err := r.inlineBlock("paragraph", nil, cell)
			return articleNode{Type: kind, Content: []articleNode{paragraph}}, err
		})
		return articleNode{Type: "tableRow", Content: cells}, err
	})
	return articleNode{Type: "table", Content: rows}, err
}

func (r markdownReader) writtenCells(row ast.Node) int {
	line, _, _ := strings.Cut(string(r.source[row.Pos():]), "\n")
	line = strings.ReplaceAll(strings.TrimSpace(line), `\|`, "")
	return strings.Count(strings.TrimSuffix(strings.TrimPrefix(line, "|"), "|"), "|") + 1
}

func (r markdownReader) image(n *ast.Image) articleNode {
	attrs := map[string]any{"src": unescape(n.Destination), "alt": r.plainText(n)}
	if len(n.Title) > 0 {
		attrs["title"] = unescape(n.Title)
	}
	return articleNode{Type: "image", Attrs: attrs}
}

func (r markdownReader) inline(parent ast.Node, marks []articleMark) ([]articleNode, error) {
	var out []articleNode
	for n := parent.FirstChild(); n != nil; n = n.NextSibling() {
		var nodes []articleNode
		var err error
		switch n := n.(type) {
		case *ast.Text:
			nodes, err = r.text(n, marks)
		case *ast.CodeSpan:
			nodes = textNode(r.plainText(n), withMark(marks, articleMark{Type: "code"}))
		case *ast.Emphasis:
			nodes, err = r.inline(n, withMark(marks, articleMark{Type: []string{"italic", "bold"}[n.Level-1]}))
		case *extast.Strikethrough:
			nodes, err = r.inline(n, withMark(marks, articleMark{Type: "strike"}))
		case *ast.Link:
			nodes, err = r.inline(n, withMark(marks, linkMark(unescape(n.Destination))))
		case *ast.AutoLink:
			href := string(n.URL(r.source))
			if n.AutoLinkType == ast.AutoLinkEmail {
				href = "mailto:" + href
			}
			nodes = textNode(string(n.Label(r.source)), withMark(marks, linkMark(href)))
		case *ast.Image:
			err = errInlineImage
		case *ast.RawHTML:
			err = errHTML
		default:
			err = fmt.Errorf("không hỗ trợ cú pháp %s", n.Kind())
		}
		if err != nil {
			return nil, err
		}
		for _, node := range nodes {
			out = appendInline(out, node)
		}
	}
	return out, nil
}

func (r markdownReader) text(n *ast.Text, marks []articleMark) ([]articleNode, error) {
	written := n.Value(r.source)
	if bytes.Contains(written, []byte("**")) || bytes.Contains(written, []byte("~~")) {
		return nil, errStrayMarks
	}
	shown := unescape(written)
	if n.SoftLineBreak() {
		shown += " "
	}
	nodes := textNode(shown, marks)
	if n.HardLineBreak() {
		nodes = append(nodes, articleNode{Type: "hardBreak"})
	}
	return nodes, nil
}

func (r markdownReader) plainText(parent ast.Node) string {
	var out strings.Builder
	for n := parent.FirstChild(); n != nil; n = n.NextSibling() {
		leaf, ok := n.(*ast.Text)
		switch {
		case !ok:
			out.WriteString(r.plainText(n))
		case parent.Kind() == ast.KindCodeSpan:
			out.WriteString(strings.ReplaceAll(string(leaf.Value(r.source)), "\n", " "))
		default:
			out.WriteString(unescape(leaf.Value(r.source)))
			if leaf.SoftLineBreak() || leaf.HardLineBreak() {
				out.WriteString(" ")
			}
		}
	}
	return out.String()
}

func eachChild(parent ast.Node, convert func(ast.Node) (articleNode, error)) ([]articleNode, error) {
	var out []articleNode
	for n := parent.FirstChild(); n != nil; n = n.NextSibling() {
		node, err := convert(n)
		if err != nil {
			return nil, err
		}
		out = append(out, node)
	}
	return out, nil
}

func orEmptyParagraph(content []articleNode) []articleNode {
	if len(content) == 0 {
		return []articleNode{{Type: "paragraph"}}
	}
	return content
}

func textNode(text string, marks []articleMark) []articleNode {
	if text == "" {
		return nil
	}
	return []articleNode{{Type: "text", Text: text, Marks: marks}}
}

func linkMark(href string) articleMark {
	return articleMark{Type: "link", Attrs: map[string]any{"href": href}}
}

func withMark(marks []articleMark, mark articleMark) []articleMark {
	if slices.ContainsFunc(marks, func(m articleMark) bool { return m.Type == mark.Type }) {
		return marks
	}
	marks = append(slices.Clone(marks), mark)
	slices.SortFunc(marks, func(a, b articleMark) int {
		return slices.Index(editorMarkOrder, a.Type) - slices.Index(editorMarkOrder, b.Type)
	})
	return marks
}

func appendInline(nodes []articleNode, next articleNode) []articleNode {
	if len(nodes) > 0 {
		last := &nodes[len(nodes)-1]
		if last.Type == "text" && next.Type == "text" && sameMarks(last.Marks, next.Marks) {
			last.Text += next.Text
			return nodes
		}
	}
	return append(nodes, next)
}

var escapedOrEntity = regexp.MustCompile("\\\\[!-/:-@\\[-`{-~]|&(?:#[0-9]{1,7}|#[xX][0-9a-fA-F]{1,6}|[A-Za-z][A-Za-z0-9]*);")

func unescape(written []byte) string {
	return escapedOrEntity.ReplaceAllStringFunc(string(written), func(found string) string {
		if found[0] == '\\' {
			return found[1:]
		}
		return html.UnescapeString(found)
	})
}
