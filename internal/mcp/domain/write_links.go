package domain

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	contactdomain "github.com/u-huey/elc-go/internal/contact/domain"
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
