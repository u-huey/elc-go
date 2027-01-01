package domain

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	contactdomain "github.com/u-huey/elc-go/internal/contact/domain"
	newsdomain "github.com/u-huey/elc-go/internal/news/domain"
)

func CheckLinks(contentType string, shown, payload json.RawMessage) error {
	old, err := decodeObject(shown)
	if err != nil {
		return err
	}
	sent, err := decodeObject(payload)
	if err != nil {
		return err
	}
	if slices.Contains(typesWithCheckedSlug, contentType) && old["slug"] != sent["slug"] {
		if err := checkSlug(sent["slug"]); err != nil {
			return err
		}
	}
	switch contentType {
	case "branch":
		return checkMapsURL(old["maps_url"], sent["maps_url"])
	case "contact":
		if old["type"] == sent["type"] && old["value"] == sent["value"] {
			return nil
		}
		return checkContactLink(sent)
	}
	return nil
}

var (
	typesWithCheckedSlug = []string{"brand", "category", "group", "hp_page", "product", "project", "project_type"}
	slugShape            = regexp.MustCompile(`^[a-z0-9-]+$`)
)

func checkSlug(value any) error {
	slug, _ := value.(string)
	if len(slug) <= newsdomain.MaxSlugLength && slugShape.MatchString(slug) {
		return nil
	}
	return invalid(fmt.Sprintf("slug: chỉ được chứa chữ thường, số và dấu gạch ngang, tối đa %d ký tự", newsdomain.MaxSlugLength))
}

func checkMapsURL(was, is any) error {
	link, _ := is.(string)
	if was == is || isAllowedLink(link) && strings.HasPrefix(link, "https://") {
		return nil
	}
	return invalid(fmt.Sprintf("maps_url: link %q không dùng được, phải là https", link))
}

func checkContactLink(contact map[string]any) error {
	channel, _ := contact["type"].(string)
	value, _ := contact["value"].(string)
	if !slices.Contains(contactTypes, channel) {
		return invalid("type: phải là một trong: " + strings.Join(contactTypes, ", "))
	}
	href := contactdomain.RehydrateContact("", channel, nil, value, false, 0, time.Time{}).Href()
	if !isAllowedLink(href) {
		return invalid(fmt.Sprintf("value: %q thành link %q không dùng được, chỉ nhận http(s), mailto, tel hoặc đường dẫn nội bộ bắt đầu bằng / hoặc #", value, href))
	}
	return nil
}
