//go:build integration

package presentation_test

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/u-huey/elc-go/internal/mcp/domain"
)

var heavySections = map[string][]string{
	"news": {"body", "seo", "images", "faqs"}, "page": {"body", "seo", "faqs"}, "service": {"body", "seo", "images", "faqs"},
	"project": {"body", "seo", "images", "faqs"}, "project_type": {"body", "seo", "images"},
	"product": {"body", "seo", "images", "variants", "faqs"}, "brand": {"body", "seo", "images", "faqs"},
	"category": {"body", "seo", "images", "faqs"}, "group": {"body", "seo", "images", "faqs"},
	"hp_page": {"body", "seo", "images", "faqs"}, "catalog_page": {"body", "seo"}, "branch": {"body", "seo", "images", "faqs"},
}

func asJSON(value any) string {
	raw, err := json.Marshal(value)
	if err != nil {
		return err.Error()
	}
	return string(raw)
}

func (r reader) idsOf(kind, query string) []string {
	r.t.Helper()
	ids := []string{}
	for _, item := range r.items("find", map[string]any{"type": kind, "query": query, "limit": 5}) {
		id, _ := item["id"].(string)
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		r.t.Fatalf("%s: nothing seeded for %q", kind, query)
	}
	return ids
}

func (r reader) open(kind, query string, include ...string) map[string]any {
	r.t.Helper()
	return r.items("get", map[string]any{"type": kind, "ids": r.idsOf(kind, query)[:1], "include": include})[0]
}

func TestGetEveryTypeWithEverySection(t *testing.T) {
	r := startReader(t, "user")
	for _, kind := range domain.ContentTypes {
		query := seededNames[kind]
		switch kind {
		case "review":
			query = "Mcpdoc tin"
		case "url":
			query = "mcp-doc-tin"
		}
		ids := r.idsOf(kind, query)
		items := r.items("get", map[string]any{"type": kind, "ids": ids, "include": heavySections[kind]})
		if len(items) != len(ids) {
			t.Errorf("%s: asked %d, got %d", kind, len(ids), len(items))
		}
		for i, item := range items {
			if item["id"] != ids[i] {
				t.Errorf("%s: item %d is %v, want %s", kind, i, item["id"], ids[i])
			}
		}
	}
}

func TestGetHeavySectionsOnlyWhenAsked(t *testing.T) {
	r := startReader(t, "user")
	light := r.open("product", "mcpdoc25")
	for _, section := range domain.Sections {
		if _, ok := light[section]; ok {
			t.Errorf("%s returned without include", section)
		}
	}
	wantAttributes := `[{"attribute_definition_id":"` + r.open("attribute", "mcpdoc")["id"].(string) + `","data_type":"number","name":"Mcpdoc công suất","unit":"HP","value_number":1.5}]`
	if light["product_line"] != "Mcpdoc dòng" || asJSON(light["attribute_values"]) != wantAttributes {
		t.Errorf("product = %v", light)
	}

	full := r.open("product", "mcpdoc25", domain.Sections...)
	variants, _ := full["variants"].([]any)
	if len(variants) != 1 {
		t.Fatalf("variants = %v", full["variants"])
	}
	variant, _ := variants[0].(map[string]any)
	if variant["mpn"] != "MCPDOC25" || asJSON(variant["sale_price"]) != "9000000" {
		t.Errorf("variant = %v", variant)
	}
	if want := []any{map[string]any{"url": "https://cdn.example.com/a.webp", "alt": "Ảnh máy"}}; !reflect.DeepEqual(full["images"], want) {
		t.Errorf("images = %v", full["images"])
	}
	if want := map[string]any{"meta_title": "SEO máy"}; !reflect.DeepEqual(full["seo"], want) {
		t.Errorf("seo = %v", full["seo"])
	}
}

func TestGetArticleAsBlocks(t *testing.T) {
	r := startReader(t, "user")
	news := r.open("news", "mcpdoc da dang", "body")
	want := `[{"index":0,"markdown":"## Mục một"},{"index":1,"locked":true,"markdown":"[video]"},{"index":2,"markdown":"Thân tin"}]`
	if asJSON(news["body"]) != want {
		t.Errorf("body = %v", news["body"])
	}
	faqs, _ := news["faq_ids"].([]any)
	if len(faqs) != 1 || !slices.Contains(r.idsOf("faq", "mcpdoc"), faqs[0].(string)) {
		t.Errorf("faq_ids = %v", news["faq_ids"])
	}
}

func TestGetHidesPersonalData(t *testing.T) {
	r := startReader(t, "super_admin")
	project := r.open("project", "mcpdoc")
	if project["client_name"] != nil || project["untrusted_testimonial"] != "Tốt, gọi [đã che]" {
		t.Errorf("project = %v", project)
	}
	r.gateway.exec(t, `UPDATE projects SET client_kind = 'business', client_name = 'Công ty Mcpdoc' WHERE slug = 'mcp-doc-du-an'`)
	if project = r.open("project", "mcpdoc"); project["client_name"] != "Công ty Mcpdoc" {
		t.Errorf("business client = %v", project["client_name"])
	}
	if redirect := r.open("redirect", "mcp-doc-cu"); redirect["note"] != "[đã che] yêu cầu" {
		t.Errorf("redirect = %v", redirect)
	}
	allowed := strings.Fields("id status created_at lead_type channel product service project untrusted_sub_type untrusted_source untrusted_page")
	for field := range r.open("lead", "") {
		if !slices.Contains(allowed, field) {
			t.Errorf("lead has field %q", field)
		}
	}
}

func TestGetRefusesAndReportsMissing(t *testing.T) {
	r := startReader(t, "user")
	id := r.idsOf("news", "mcpdoc da dang")[0]
	for name, args := range map[string]map[string]any{
		"unknown type":     {"type": "user", "ids": []string{id}},
		"no id":            {"type": "news", "ids": []string{}},
		"six ids":          {"type": "news", "ids": []string{id, id, id, id, id, id}},
		"wrong section":    {"type": "news", "ids": []string{id}, "include": []string{"variants"}},
		"faqs of a type":   {"type": "project_type", "ids": []string{id}, "include": []string{"faqs"}},
		"section for lead": {"type": "lead", "ids": []string{id}, "include": []string{"body"}},
	} {
		if !r.call("get", args).IsError {
			t.Errorf("%s: accepted", name)
		}
	}
	result := r.call("get", map[string]any{"type": "news", "ids": []string{id, "khong-co"}})
	body, _ := result.StructuredContent.(map[string]any)
	if !reflect.DeepEqual(body["not_found"], []any{"khong-co"}) || len(body["items"].([]any)) != 1 {
		t.Errorf("got %s", textOf(result))
	}
}

func TestGetLeavesOutBodiesOverTheLimit(t *testing.T) {
	r := startReader(t, "user")
	r.gateway.exec(t, `UPDATE news SET content = jsonb_build_object('type', 'doc', 'content', jsonb_build_array(
		jsonb_build_object('type', 'paragraph', 'content', jsonb_build_array(
			jsonb_build_object('type', 'text', 'text', repeat('ạ', CASE slug WHEN 'mcp-doc-tin' THEN 40000 ELSE 70000 END))))))
		WHERE slug IN ('mcp-doc-tin', 'mcp-doc-tin-nhap')`)
	short, long := r.idsOf("news", "mcpdoc da dang")[0], r.idsOf("news", "mcpdoc nhap")[0]
	ask := func(ids ...string) []map[string]any {
		return r.items("get", map[string]any{"type": "news", "ids": ids, "include": []string{"body"}})
	}

	both := ask(short, long)
	if both[0]["body"] == nil || both[0]["body_omitted"] != nil {
		t.Error("the first article must come whole")
	}
	if both[1]["body"] != nil || both[1]["body_omitted"] != domain.BodyOmittedMsg || both[1]["id"] != long {
		t.Errorf("the article over the limit: omitted = %v", both[1]["body_omitted"])
	}
	if alone := ask(long)[0]; alone["body"] == nil || alone["body_omitted"] != nil {
		t.Error("a long article asked alone must come whole")
	}
}
