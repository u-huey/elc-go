//go:build integration

package presentation_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.uber.org/zap"

	changesapplication "github.com/u-huey/elc-go/internal/changes/application"
	changesinfra "github.com/u-huey/elc-go/internal/changes/infrastructure"
	"github.com/u-huey/elc-go/internal/mcp/presentation"
	oauthapplication "github.com/u-huey/elc-go/internal/oauth/application"
	redirectpresentation "github.com/u-huey/elc-go/internal/redirect/presentation"
)

const seedPrefix = "mcp-doc-"

var neverReturned = []string{
	"0901234567", "901.234.567", "khach@example.com", "nhanvien@example.com", "Trần Bí Mật", "Lời nhắn kín",
	"Ghi chú kín", "gclid-kin", "ga-kin", "session-kin", "203.0.113.9", "Trình duyệt kín", "7654321", "cost_price",
	"tep-kin.pdf", "nguồn lạ", "loại lạ", "trang-la", "Hợp đồng kín",
}

var seedReadable = []string{
	`INSERT INTO group_categories (name, slug) VALUES ('Mcpdoc nhóm', 'mcp-doc-nhom')`,
	`INSERT INTO categories (name, slug, group_id, content, meta_title) SELECT 'Mcpdoc danh mục', 'mcp-doc-danh-muc', id,
		'{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Thân danh mục"}]}]}', 'SEO danh mục'
		FROM group_categories WHERE slug = 'mcp-doc-nhom'`,
	`INSERT INTO brands (name, slug) VALUES ('Mcpdoc hãng', 'mcp-doc-hang')`,
	`INSERT INTO product_lines (brand_id, code, name, tier_rank) SELECT id, 'mcp-doc-dong', 'Mcpdoc dòng', 1 FROM brands WHERE slug = 'mcp-doc-hang'`,
	`INSERT INTO attribute_definitions (code, name, data_type, unit) VALUES ('mcp-doc-thuoc-tinh', 'Mcpdoc công suất', 'number', 'HP')`,
	`INSERT INTO products (name, slug, status, category_id, brand_id, product_line_id, images, variant_mpns, price_min, price_max, meta_title, description)
		SELECT 'Mcpdoc Máy lạnh Đại Kim', 'mcp-doc-san-pham', 'published', c.id, b.id, l.id,
			'[{"url":"https://cdn.example.com/a.webp","alt":"Ảnh máy"}]', 'MCPDOC25', 9000000, 9500000, 'SEO máy',
			'{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Thân sản phẩm"}]}]}'
		FROM categories c, brands b, product_lines l
		WHERE c.slug = 'mcp-doc-danh-muc' AND b.slug = 'mcp-doc-hang' AND l.code = 'mcp-doc-dong'`,
	`INSERT INTO product_variants (product_id, mpn, sku, is_default, original_price, sale_price, cost_price)
		SELECT id, 'MCPDOC25', 'mcp-doc-sku', true, 9500000, 9000000, 7654321 FROM products WHERE slug = 'mcp-doc-san-pham'`,
	`INSERT INTO product_attribute_values (product_id, attribute_definition_id, value_number)
		SELECT p.id, a.id, 1.5 FROM products p, attribute_definitions a WHERE p.slug = 'mcp-doc-san-pham' AND a.code = 'mcp-doc-thuoc-tinh'`,
	`INSERT INTO hp_pages (name, slug) VALUES ('Mcpdoc trang 2HP', 'mcp-doc-cong-suat')`,
	`INSERT INTO project_type (name, slug) VALUES ('Mcpdoc loại công trình', 'mcp-doc-loai')`,
	`INSERT INTO projects (title, slug, is_published, project_type_id, province, client_name, client_kind, client_consent_note, testimonial_author, testimonial_quote, brands)
		SELECT 'Mcpdoc dự án', 'mcp-doc-du-an', true, id, 'Hồ Chí Minh', 'Trần Bí Mật', 'person', 'Hợp đồng kín', 'Trần Bí Mật',
			'Tốt, gọi 0901234567', ARRAY['Daikin'] FROM project_type WHERE slug = 'mcp-doc-loai'`,
	`INSERT INTO services (title, slug, is_published, line) VALUES ('Mcpdoc dịch vụ', 'mcp-doc-dich-vu', true, 'dich-vu')`,
	`INSERT INTO pages (title, slug, is_published, content) VALUES ('Mcpdoc trang', 'mcp-doc-trang', true, '{"type":"doc","content":[]}')`,
	`INSERT INTO news (title, slug, is_published, excerpt, meta_title, meta_description, images, content) VALUES
		('Mcpdoc tin đã đăng', 'mcp-doc-tin', true, 'Tóm tắt tin', 'SEO tin', 'Mô tả tin', '[{"url":"https://cdn.example.com/tin.webp"}]',
		'{"type":"doc","content":[{"type":"heading","attrs":{"level":2},"content":[{"type":"text","text":"Mục một"}]},{"type":"video","attrs":{"src":"x"}},{"type":"paragraph","content":[{"type":"text","text":"Thân tin"}]}]}'),
		('Mcpdoc tin nháp', 'mcp-doc-tin-nhap', false, '', NULL, NULL, '[]', '{}')`,
	`INSERT INTO news (title, slug, is_published, deleted_at, content) VALUES ('Mcpdoc tin đã xoá', 'mcp-doc-tin-xoa', false, now(), '{}')`,
	`INSERT INTO branches (name, slug, address, phone, email, maps_url, maps_embed, is_published, description) VALUES
		('Mcpdoc chi nhánh', 'mcp-doc-chi-nhanh', '1 Đường Thử', '02812345678', 'chinhanh@example.org', '', '', true, '{}')`,
	`INSERT INTO contacts (type, label, value, is_active) VALUES ('hotline', 'Mcpdoc hotline', '02812345678', true)`,
	`INSERT INTO faqs (owner_type, owner_id, question, answer, is_published) SELECT 'news', id, 'Mcpdoc hỏi gì?', 'Đáp án', true FROM news WHERE slug = 'mcp-doc-tin'`,
	`INSERT INTO reviews (news_id, rating, comment, reviewer_name, reviewer_phone, source_ip, user_agent)
		SELECT id, 5, 'Rất tốt, gọi 0901234567 hoặc +84 901.234.567, khach@example.com', 'Trần Bí Mật', '0901234567', '203.0.113.9', 'Trình duyệt kín' FROM news WHERE slug = 'mcp-doc-tin'`,
	`INSERT INTO redirects (from_path, to_path, note) VALUES ('/mcp-doc-cu', '/mcp-doc-moi', 'nhanvien@example.com yêu cầu')`,
	`INSERT INTO inquiries (name, phone, email, message, product_id, internal_note, source_ip, user_agent, gclid, ga_client_id, session_id,
			lead_type, sub_type, utm_source, attachments, qualify_data)
		SELECT 'Trần Bí Mật', '0901234567', 'khach@example.com', 'Lời nhắn kín', id, 'Ghi chú kín', '203.0.113.9', 'Trình duyệt kín',
			'gclid-kin', 'ga-kin', 'session-kin', 'product', 'loại lạ 0901234567', 'nguồn lạ', '[{"name":"tep-kin.pdf"}]',
			'{"pagePath":"/trang-la/0901234567","ghi_chu":"Lời nhắn kín"}' FROM products WHERE slug = 'mcp-doc-san-pham'`,
	`INSERT INTO inquiries (name, phone, lead_type, sub_type, utm_source, qualify_data, internal_note) VALUES
		('Trần Bí Mật', '0901234567', 'product', 'mcp-doc-danh-muc', 'Google', '{"pagePath":"/mcp-doc-cu?sdt=0901234567"}', 'Ghi chú kín')`,
}

var clearReadable = []string{
	`DELETE FROM inquiries WHERE name = 'Trần Bí Mật'`,
	`DELETE FROM reviews WHERE reviewer_name = 'Trần Bí Mật'`,
	`DELETE FROM faqs WHERE question LIKE 'Mcpdoc%'`,
	`DELETE FROM contacts WHERE label LIKE 'Mcpdoc%'`,
	`DELETE FROM products WHERE slug LIKE 'mcp-doc-%'`,
	`DELETE FROM projects WHERE slug LIKE 'mcp-doc-%'`,
	`DELETE FROM product_lines WHERE code LIKE 'mcp-doc-%'`,
	`DELETE FROM attribute_definitions WHERE code LIKE 'mcp-doc-%'`,
	`DELETE FROM categories WHERE slug LIKE 'mcp-doc-%'`,
	`DELETE FROM group_categories WHERE slug LIKE 'mcp-doc-%'`,
	`DELETE FROM brands WHERE slug LIKE 'mcp-doc-%'`,
	`DELETE FROM hp_pages WHERE slug LIKE 'mcp-doc-%'`,
	`DELETE FROM project_type WHERE slug LIKE 'mcp-doc-%'`,
	`DELETE FROM services WHERE slug LIKE 'mcp-doc-%'`,
	`DELETE FROM pages WHERE slug LIKE 'mcp-doc-%'`,
	`DELETE FROM news WHERE slug LIKE 'mcp-doc-%'`,
	`DELETE FROM branches WHERE slug LIKE 'mcp-doc-%'`,
	`DELETE FROM redirects WHERE from_path LIKE '/mcp-doc-%'`,
	`DELETE FROM urls WHERE path LIKE '%mcp-doc-%'`,
}

type reader struct {
	t       *testing.T
	gateway gateway
	session *sdk.ClientSession
	userID  string
}

func startReader(t *testing.T, role string) reader {
	t.Helper()
	g := startGateway(t)
	releases := changesapplication.NewService(changesinfra.NewStore(g.pool), flaggedApprovers{})
	releases.Register(redirectpresentation.ReleaseEntity, redirectpresentation.ReleaseChanges{Repo: redirectpresentation.NewReleaseStore})
	router := chi.NewRouter()
	router.Method(http.MethodPost, "/mcp", presentation.NewHandler(
		oauthapplication.NewService(g.repo), readOnlyConfig, presentation.Tools(g.pool, releases), zap.NewNop()))
	g.server = httptest.NewServer(router)
	t.Cleanup(g.server.Close)
	clear := func() {
		for _, statement := range clearReadable {
			g.exec(t, statement)
		}
	}
	clear()
	t.Cleanup(clear)
	for _, statement := range seedReadable {
		g.exec(t, statement)
	}
	s := g.connect(t, role)
	return reader{t: t, gateway: g, session: g.openClient(t, s), userID: s.userID}
}

func (r reader) call(tool string, args map[string]any) *sdk.CallToolResult {
	r.t.Helper()
	result, err := r.session.CallTool(context.Background(), &sdk.CallToolParams{Name: tool, Arguments: args})
	if err != nil {
		r.t.Fatalf("%s %v: %v", tool, args, err)
	}
	for _, secret := range neverReturned {
		if strings.Contains(textOf(result), secret) {
			r.t.Errorf("%s %v leaks %q: %s", tool, args, secret, textOf(result))
		}
	}
	return result
}

func (r reader) items(tool string, args map[string]any) []map[string]any {
	r.t.Helper()
	result := r.call(tool, args)
	if result.IsError {
		r.t.Fatalf("%s %v: %s", tool, args, textOf(result))
	}
	body, _ := result.StructuredContent.(map[string]any)
	list, _ := body["items"].([]any)
	items := make([]map[string]any, len(list))
	for i, item := range list {
		items[i], _ = item.(map[string]any)
	}
	return items
}
