package domain

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strings"
	"unicode"
)

var headingForbids = map[float64][]string{
	2: {"bold", "italic", "link"},
	3: {"bold", "italic"},
}

type articleRules struct {
	imageBase   string
	knownImages map[string]bool
	knownLinks  map[string]map[string]any
}

func newArticleRules(doc articleNode, imageBase string) articleRules {
	rules := articleRules{imageBase: imageBase, knownImages: map[string]bool{}, knownLinks: map[string]map[string]any{}}
	rules.learn(doc)
	return rules
}

func (r articleRules) preferLinksOf(block json.RawMessage) articleRules {
	var node articleNode
	if json.Unmarshal(block, &node) == nil {
		r.knownLinks = maps.Clone(r.knownLinks)
		r.learn(node)
	}
	return r
}

func (r articleRules) learn(n articleNode) {
	if src, ok := n.Attrs["src"].(string); ok && n.Type == "image" {
		r.knownImages[src] = true
	}
	for _, mark := range n.Marks {
		if href, ok := mark.Attrs["href"].(string); ok && mark.Type == "link" && isPlainLink(mark.Attrs) {
			r.knownLinks[href] = mark.Attrs
		}
	}
	for _, child := range n.Content {
		r.learn(child)
	}
}

func (r articleRules) apply(nodes []articleNode) error {
	for _, n := range nodes {
		if err := r.check(n); err != nil {
			return err
		}
		if err := r.apply(n.Content); err != nil {
			return err
		}
	}
	return nil
}

func (r articleRules) check(n articleNode) error {
	switch n.Type {
	case "heading":
		return checkHeading(n)
	case "image":
		src, _ := n.Attrs["src"].(string)
		if !r.knownImages[src] && !isOwnImage(src, r.imageBase) {
			return fmt.Errorf("ảnh %q không nằm trên máy ảnh ELC", src)
		}
	case "text":
		if len(n.Marks) > 1 && hasMark(n, "code") {
			return errors.New("chữ dạng code không đi cùng đậm, nghiêng, gạch ngang hay liên kết")
		}
		for i, mark := range n.Marks {
			if mark.Type != "link" {
				continue
			}
			href, _ := mark.Attrs["href"].(string)
			if !isAllowedLink(href) {
				return fmt.Errorf("liên kết %q không dùng được, chỉ nhận http(s), mailto, tel hoặc đường dẫn nội bộ bắt đầu bằng / hoặc #", href)
			}
			if attrs, ok := r.knownLinks[href]; ok {
				n.Marks[i].Attrs = attrs
			}
		}
	}
	return nil
}

func checkHeading(n articleNode) error {
	level, _ := n.Attrs["level"].(float64)
	forbidden, ok := headingForbids[level]
	if !ok {
		return errors.New("tiêu đề chỉ có hai cấp, ## hoặc ###")
	}
	for _, child := range n.Content {
		for _, mark := range forbidden {
			if hasMark(child, mark) {
				return fmt.Errorf("tiêu đề cấp %v không nhận %s", level, strings.Join(forbidden, ", "))
			}
		}
	}
	return nil
}

func hasMark(n articleNode, kind string) bool {
	return slices.ContainsFunc(n.Marks, func(m articleMark) bool { return m.Type == kind })
}

func isAllowedLink(href string) bool {
	u, err := url.Parse(href)
	if err != nil || hasUnsafeURLChar(href) {
		return false
	}
	switch u.Scheme {
	case "http", "https":
		return u.Host != ""
	case "mailto", "tel":
		return u.Opaque != ""
	}
	return strings.HasPrefix(href, "#") || strings.HasPrefix(href, "/") && !strings.HasPrefix(href, "//")
}

func hasUnsafeURLChar(raw string) bool {
	return strings.Contains(raw, `\`) || strings.ContainsFunc(raw, unicode.IsControl)
}

func isOwnImage(src, base string) bool {
	image, err := url.Parse(src)
	own, baseErr := url.Parse(base)
	return err == nil && baseErr == nil && !hasUnsafeURLChar(src) && own.Host != "" &&
		image.Scheme == "https" && image.Host == own.Host && image.User == nil && len(image.Path) > 1
}
