package domain

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

const (
	ReplaceBlock = "replace"
	InsertAfter  = "insert_after"
	DeleteBlock  = "delete"
)

type BodyEdit struct {
	Op       string `json:"op"`
	Index    int    `json:"index"`
	Markdown string `json:"markdown,omitempty"`
}

func BodyFromMarkdown(markdown, imageBase string) (json.RawMessage, error) {
	blocks, err := newBlocks(markdown, newArticleRules(articleNode{}, imageBase))
	if err != nil {
		return nil, err
	}
	return encodeJSON(map[string]any{"type": "doc", "content": blocks})
}

func ApplyBodyEdits(body json.RawMessage, edits []BodyEdit, imageBase string) (json.RawMessage, error) {
	fields, content, doc, err := openBody(body)
	if err != nil {
		return nil, err
	}
	editor := bodyEditor{
		content: content, rules: newArticleRules(doc, imageBase),
		blocks: map[int]Block{}, changed: map[int][]json.RawMessage{}, inserted: map[int][]json.RawMessage{},
	}
	for _, block := range ArticleBlocks(body) {
		editor.blocks[block.Index] = block
	}
	for _, edit := range edits {
		if err := editor.apply(edit); err != nil {
			return nil, fmt.Errorf("khối %d: %w", edit.Index, err)
		}
	}
	result := editor.result()
	if len(result) == 0 {
		return nil, errors.New("bài phải còn ít nhất một khối")
	}
	if fields["content"], err = encodeJSON(result); err != nil {
		return nil, err
	}
	return encodeJSON(fields)
}

func openBody(body json.RawMessage) (fields map[string]json.RawMessage, content []json.RawMessage, doc articleNode, err error) {
	if len(body) == 0 {
		body = json.RawMessage(`null`)
	}
	if json.Unmarshal(body, &doc) != nil || json.Unmarshal(body, &fields) != nil {
		return nil, nil, doc, errors.New("nội dung bài không đọc được, không sửa theo khối được")
	}
	if fields == nil {
		fields = map[string]json.RawMessage{}
	}
	if fields["type"] == nil {
		fields["type"] = json.RawMessage(`"doc"`)
	}
	if fields["content"] != nil {
		err = json.Unmarshal(fields["content"], &content)
	}
	return fields, content, doc, err
}

type bodyEditor struct {
	content  []json.RawMessage
	blocks   map[int]Block
	rules    articleRules
	changed  map[int][]json.RawMessage
	inserted map[int][]json.RawMessage
}

func (e bodyEditor) apply(edit BodyEdit) (err error) {
	target := e.changed
	switch edit.Op {
	case InsertAfter:
		target = e.inserted
	case ReplaceBlock, DeleteBlock:
	default:
		return fmt.Errorf("không có thao tác %q", edit.Op)
	}
	isHead := edit.Op == InsertAfter && edit.Index == -1
	if !isHead && (edit.Index < 0 || edit.Index >= len(e.content)) {
		return errors.New("không có trong bài")
	}
	if _, twice := target[edit.Index]; twice {
		return errors.New("bị sửa hai lần trong cùng một lượt")
	}
	current := e.blocks[edit.Index]
	switch {
	case edit.Op != InsertAfter && current.Locked:
		return errors.New("bị khoá vì có định dạng Markdown không giữ được, chỉ sửa được trong trang quản trị")
	case edit.Op == DeleteBlock:
		target[edit.Index] = nil
	case edit.Op == ReplaceBlock && current.Markdown != "" && strings.Trim(edit.Markdown, "\n") == current.Markdown:
		target[edit.Index] = e.content[edit.Index : edit.Index+1]
	case edit.Op == ReplaceBlock:
		target[edit.Index], err = newBlocks(edit.Markdown, e.rules.preferLinksOf(e.content[edit.Index]))
	default:
		target[edit.Index], err = newBlocks(edit.Markdown, e.rules)
	}
	return err
}

func (e bodyEditor) result() []json.RawMessage {
	result := append([]json.RawMessage{}, e.inserted[-1]...)
	for i, original := range e.content {
		if changed, ok := e.changed[i]; ok {
			result = append(result, changed...)
		} else {
			result = append(result, original)
		}
		result = append(result, e.inserted[i]...)
	}
	return result
}

func newBlocks(markdown string, rules articleRules) ([]json.RawMessage, error) {
	nodes, err := parseMarkdown(markdown)
	if err != nil {
		return nil, err
	}
	if len(nodes) == 0 {
		return nil, errors.New("thiếu nội dung Markdown; muốn bỏ khối thì dùng delete")
	}
	if err := rules.apply(nodes); err != nil {
		return nil, err
	}
	blocks := make([]json.RawMessage, len(nodes))
	for i, node := range nodes {
		if written, lossy := writeMarkdown([]articleNode{node}); lossy || !readsBack(written) {
			return nil, fmt.Errorf("không đọc ngược lại được đoạn %q, hãy viết đơn giản hơn", written)
		}
		if blocks[i], err = encodeJSON(node); err != nil {
			return nil, err
		}
	}
	return blocks, nil
}

func encodeJSON(value any) (json.RawMessage, error) {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	err := encoder.Encode(value)
	return bytes.TrimSpace(out.Bytes()), err
}
