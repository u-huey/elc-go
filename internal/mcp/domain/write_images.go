package domain

import (
	"encoding/json"
	"fmt"
)

func CompleteImages(sent any, current json.RawMessage, imageBase string) error {
	known, err := imagesOf(current)
	if err != nil {
		return err
	}
	images, _ := sent.([]any)
	for i, item := range images {
		image, _ := item.(map[string]any)
		url, _ := image["url"].(string)
		old, exists := known[url]
		if !exists && !isOwnImage(url, imageBase) {
			return invalid(fmt.Sprintf("images[%d].url: ảnh %q không nằm trên máy ảnh ELC", i, url))
		}
		for key, value := range old {
			if _, given := image[key]; !given {
				image[key] = value
			}
		}
	}
	return nil
}

func CheckImageURLs(contentType string, sent map[string]any, current json.RawMessage, imageBase string) error {
	known := map[string]any{}
	if len(current) > 0 {
		if err := json.Unmarshal(current, &known); err != nil {
			return err
		}
	}
	for _, field := range writeFields[contentType] {
		url, given := sent[field.Name].(string)
		if field.Kind != imageURLKind || !given || url == "" || url == known[field.Name] || isOwnImage(url, imageBase) {
			continue
		}
		return invalid(fmt.Sprintf("%s: ảnh %q không nằm trên máy ảnh ELC", field.Name, url))
	}
	return nil
}

func imagesOf(current json.RawMessage) (map[string]map[string]any, error) {
	var item struct {
		Images []map[string]any `json:"images"`
	}
	if len(current) > 0 {
		if err := json.Unmarshal(current, &item); err != nil {
			return nil, err
		}
	}
	known := map[string]map[string]any{}
	for _, image := range item.Images {
		if url, ok := image["url"].(string); ok && known[url] == nil {
			known[url] = image
		}
	}
	return known, nil
}
