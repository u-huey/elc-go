//go:build integration

package presentation_test

import (
	"context"
	"strings"
	"testing"

	"github.com/u-huey/elc-go/internal/mcp/domain"
)

var seededNames = map[string]string{
	"news": "Mcpdoc tin đã đăng", "page": "Mcpdoc trang", "service": "Mcpdoc dịch vụ", "project": "Mcpdoc dự án",
	"project_type": "Mcpdoc loại công trình", "product": "Mcpdoc Máy lạnh Đại Kim", "product_line": "Mcpdoc dòng",
	"brand": "Mcpdoc hãng", "category": "Mcpdoc danh mục", "group": "Mcpdoc nhóm", "attribute": "Mcpdoc công suất",
	"hp_page": "Mcpdoc trang 2HP", "catalog_page": "Trang Tất cả sản phẩm", "branch": "Mcpdoc chi nhánh", "contact": "Mcpdoc hotline", "faq": "Mcpdoc hỏi gì?",
	"redirect": "/mcp-doc-cu", "redirect_release": "Nháp chuyển hướng",
}

func TestFindEveryType(t *testing.T) {
	r := startReader(t, "user")
	for _, kind := range domain.ContentTypes {
		query := seededNames[kind]
		switch kind {
		case "review":
			query = "Mcpdoc tin"
		case "url":
			query = "mcp-doc-tin"
		}
		items := r.items("find", map[string]any{"type": kind, "query": query})
		if len(items) == 0 {
			t.Errorf("%s: seeded row not found", kind)
			continue
		}
		for _, item := range items {
			if item["id"] == nil || item["status"] == nil && !strings.HasPrefix(kind, "redirect") {
				t.Errorf("%s: no id or status: %v", kind, item)
			}
			for field, value := range item {
				if value == nil || value == "" {
					t.Errorf("%s: empty field %s", kind, field)
				}
			}
		}
		if want := seededNames[kind]; want != "" && items[0]["name"] != want {
			t.Errorf("%s: got %v, want %q", kind, items[0], want)
		}
	}
}

func TestFindMatchesAndFilters(t *testing.T) {
	r := startReader(t, "user")
	names := func(args map[string]any) string {
		found := []string{}
		for _, item := range r.items("find", args) {
			name, _ := item["name"].(string)
			found = append(found, strings.TrimPrefix(name, "Mcpdoc "))
		}
		return strings.Join(found, "|")
	}
	for _, c := range []struct {
		status string
		want   []string
		not    []string
	}{
		{"", []string{"đã đăng", "nháp"}, []string{"đã xoá"}},
		{"draft", []string{"nháp"}, []string{"đã đăng", "đã xoá"}},
		{"published", []string{"đã đăng"}, []string{"nháp", "đã xoá"}},
		{"deleted", []string{"đã xoá"}, []string{"đã đăng", "nháp"}},
		{"all", []string{"đã đăng", "nháp", "đã xoá"}, nil},
	} {
		got := names(map[string]any{"type": "news", "query": "mcpdoc", "status": c.status})
		for _, want := range c.want {
			if !strings.Contains(got, want) {
				t.Errorf("status %q: %q misses %q", c.status, got, want)
			}
		}
		for _, not := range c.not {
			if strings.Contains(got, not) {
				t.Errorf("status %q: %q has %q", c.status, got, not)
			}
		}
	}
	for _, query := range []string{"dai kim may", "ĐẠI KIM", "mcpdoc25"} {
		if got := names(map[string]any{"type": "product", "query": query}); got != "Máy lạnh Đại Kim" {
			t.Errorf("query %q: got %q", query, got)
		}
	}
	if got := names(map[string]any{"type": "product", "query": "mcpdoc %"}); got != "" {
		t.Errorf("%% must not be a wildcard, got %q", got)
	}
	product := r.items("find", map[string]any{"type": "product", "query": "mcpdoc25"})[0]
	if path, _ := product["path"].(string); !strings.Contains(path, "mcp-doc-san-pham") {
		t.Errorf("product path = %v", product["path"])
	}
	if got := r.items("find", map[string]any{"type": "news", "query": "mcpdoc", "status": "all", "limit": 1}); len(got) != 1 {
		t.Errorf("limit 1: got %d items", len(got))
	}
}

func TestFindRefuses(t *testing.T) {
	r := startReader(t, "user")
	for name, args := range map[string]map[string]any{
		"unknown type":      {"type": "user"},
		"lead by keyword":   {"type": "lead", "query": "0901234567"},
		"lead by status":    {"type": "lead", "status": "draft"},
		"unknown status":    {"type": "news", "status": "proposed"},
		"more than 20 rows": {"type": "news", "limit": 21},
	} {
		if !r.call("find", args).IsError {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestFindHidesPersonalData(t *testing.T) {
	r := startReader(t, "super_admin")
	for _, query := range []string{"0901234567", "khach@example.com", "Bí Mật"} {
		r.session = r.gateway.openClient(t, r.gateway.connect(t, "super_admin"))
		for _, kind := range domain.ContentTypes {
			if kind == "lead" {
				continue
			}
			if items := r.items("find", map[string]any{"type": kind, "query": query, "status": ""}); len(items) != 0 {
				t.Errorf("%s: %q confirms a person: %v", kind, query, items)
			}
		}
	}

	leads := r.items("find", map[string]any{"type": "lead"})
	allowed := " id status created_at lead_type channel product service project untrusted_sub_type untrusted_source untrusted_page "
	var known, unknown bool
	for _, lead := range leads {
		for field := range lead {
			if !strings.Contains(allowed, " "+field+" ") {
				t.Errorf("lead has field %q", field)
			}
		}
		got := [3]any{lead["untrusted_sub_type"], lead["untrusted_source"], lead["untrusted_page"]}
		known = known || got == [3]any{"mcp-doc-danh-muc", "google", "/mcp-doc-cu"}
		unknown = unknown || got == [3]any{"khác", "khác", "khác"}
	}
	if !known || !unknown {
		t.Errorf("leads = %v", leads)
	}

	review := r.items("find", map[string]any{"type": "review", "query": "Mcpdoc tin"})[0]
	if review["untrusted_comment"] != "Rất tốt, gọi [đã che] hoặc [đã che], [đã che]" {
		t.Errorf("review = %v", review)
	}
}

func TestFindIsShortByDefaultAndDropsZeroPrice(t *testing.T) {
	r := startReader(t, "user")
	exec := func(sql string) {
		if _, err := r.gateway.pool.Exec(context.Background(), sql); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO news (title, slug) SELECT 'Mcpgon tin ' || n, 'mcp-gon-' || n FROM generate_series(1, 12) n`)
	t.Cleanup(func() { exec(`DELETE FROM news WHERE slug LIKE 'mcp-gon-%'`) })
	exec(`UPDATE products SET price_min = 0, price_max = 0 WHERE slug = 'mcp-doc-san-pham'`)

	for limit, want := range map[int]int{0: 10, 20: 12} {
		args := map[string]any{"type": "news", "query": "mcpgon"}
		if limit > 0 {
			args["limit"] = limit
		}
		if got := len(r.items("find", args)); got != want {
			t.Errorf("limit %d: %d rows, want %d", limit, got, want)
		}
	}
	product := r.items("find", map[string]any{"type": "product", "query": "mcpdoc25"})[0]
	if product["price_min"] != nil || product["price_max"] != nil {
		t.Errorf("zero price must be dropped: %v", product)
	}
}
