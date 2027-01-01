//go:build integration

package presentation_test

import (
	"strings"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func (g gateway) openWriter(t *testing.T, role string) (*sdk.ClientSession, staff) {
	t.Helper()
	s := g.connect(t, role)
	g.setScopes(t, s, "elc.read", "elc.write")
	return g.openClient(t, s), s
}

func TestDescribeFollowsTheRole(t *testing.T) {
	d := startDesk(t)
	g := d.gateway
	for role, want := range map[string]string{
		"user": `{"limits":{"open_left":20,"writes_left_today":50},"types":[{"actions":["create","update","restore"],"type":"news"},{"actions":["create","update","restore"],"type":"page"},` +
			`{"actions":["create","update","restore"],"type":"service"},{"actions":["create","update","reorder"],"type":"faq"},` +
			`{"actions":["create","update","restore"],"type":"brand"},{"actions":["create","update","restore"],"type":"category"},{"actions":["create","update","restore"],"type":"group"},{"actions":["create","update","restore"],"type":"attribute"},` +
			`{"actions":["create","update","restore"],"type":"product_line"},{"actions":["create","update","restore"],"type":"hp_page"},{"actions":["update"],"type":"catalog_page"},{"actions":["create","update","restore","archive","unarchive"],"type":"product"},` +
			`{"actions":["create","update","restore"],"type":"project"},{"actions":["create","update"],"type":"project_type"},{"actions":["create","update"],"type":"branch"},{"actions":["create","update"],"type":"contact"},{"actions":["update"],"type":"url"},{"actions":["create","update"],"type":"redirect"}]}`,
		"admin": `{"limits":{"open_left":20,"writes_left_today":50},"types":[{"actions":["create","update","restore","delete"],"type":"news"},{"actions":["create","update","restore","delete"],"type":"page"},` +
			`{"actions":["create","update","restore","delete"],"type":"service"},{"actions":["create","update","reorder","delete"],"type":"faq"},` +
			`{"actions":["create","update","restore","delete"],"type":"brand"},{"actions":["create","update","restore","delete"],"type":"category"},{"actions":["create","update","restore","delete"],"type":"group"},{"actions":["create","update","restore","delete"],"type":"attribute"},` +
			`{"actions":["create","update","restore","delete"],"type":"product_line"},{"actions":["create","update","restore","delete"],"type":"hp_page"},{"actions":["update"],"type":"catalog_page"},{"actions":["create","update","restore","delete","archive","unarchive"],"type":"product"},` +
			`{"actions":["create","update","restore","delete"],"type":"project"},{"actions":["create","update","delete"],"type":"project_type"},{"actions":["create","update","delete"],"type":"branch"},{"actions":["create","update","delete"],"type":"contact"},{"actions":["update"],"type":"url"},{"actions":["create","update","delete"],"type":"redirect"},{"actions":["update"],"type":"redirect_release"}]}`,
	} {
		session, _ := g.openWriter(t, role)
		result, err := callWrite(session, "describe", nil)
		if err != nil || asJSON(result.StructuredContent) != want {
			t.Errorf("%s: %v\ngot  %s\nwant %s", role, err, asJSON(result.StructuredContent), want)
		}
		for _, contentType := range []string{"news", "page", "service", "faq", "brand", "category", "group", "attribute", "product_line", "hp_page", "catalog_page", "product", "project", "project_type", "branch", "contact", "url"} {
			result, err := callWrite(session, "describe", map[string]any{"type": contentType})
			if err != nil || result.IsError {
				t.Fatalf("%s %s: %v %s", role, contentType, err, textOf(result))
			}
			out := asJSON(result.StructuredContent)
			if strings.Contains(out, `"delete"`) != (role == "admin" && contentType != "catalog_page" && contentType != "url") || strings.Contains(out, "cost") || strings.Contains(out, "client_") || strings.Contains(out, "testimonial") ||
				strings.Contains(out, `"body":true`) == (contentType == "faq" || contentType == "attribute" || contentType == "product_line" || contentType == "contact" || contentType == "url") ||
				strings.Contains(out, "chu-de:chon-mua") != (contentType == "news" || contentType == "service" || contentType == "project" || contentType == "product") {
				t.Errorf("%s %s: %s", role, contentType, out)
			}
			labelled := contentType == "news" || contentType == "service" || contentType == "project"
			if strings.Contains(out, `"he:`) != labelled || strings.Contains(out, `"hang:`) != labelled {
				t.Errorf("%s %s derived labels: %s", role, contentType, out)
			}
		}
	}
	session, _ := g.openWriter(t, "user")
	result, err := callWrite(session, "describe", map[string]any{"type": "lead"})
	if err != nil || !result.IsError || !strings.HasPrefix(textOf(result), "VALIDATION_ERROR: ") {
		t.Errorf("lead: %v %s", err, textOf(result))
	}
}
