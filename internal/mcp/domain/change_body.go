package domain

import (
	"encoding/json"
	"slices"
)

var typesWithArticleInDescription = []string{"product", "project", "branch"}

func ArticleField(contentType string) string {
	if slices.Contains(typesWithArticleInDescription, contentType) {
		return "description"
	}
	return "content"
}

func ChangeBody(entityType string, payload json.RawMessage) ([]Block, error) {
	if len(payload) == 0 {
		return nil, nil
	}
	var sent map[string]json.RawMessage
	if err := json.Unmarshal(payload, &sent); err != nil {
		return nil, err
	}
	field := ArticleField(entityType)
	if sent[field] == nil {
		return nil, nil
	}
	blocks := ArticleBlocks(sent[field])
	for i, block := range blocks {
		if shown := MaskEmails(block.Markdown); shown != block.Markdown {
			blocks[i].Markdown, blocks[i].Locked = shown, true
		}
	}
	return blocks, nil
}
