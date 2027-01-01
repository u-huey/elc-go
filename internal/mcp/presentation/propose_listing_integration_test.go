//go:build integration

package presentation_test

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	changesapplication "github.com/u-huey/elc-go/internal/changes/application"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	changesinfra "github.com/u-huey/elc-go/internal/changes/infrastructure"
	"github.com/u-huey/elc-go/internal/platform/db"
	productapplication "github.com/u-huey/elc-go/internal/product/application"
	productdomain "github.com/u-huey/elc-go/internal/product/domain"
	productinfra "github.com/u-huey/elc-go/internal/product/infrastructure"
)

const emptyCatalogPage = "UPDATE product_catalog_page SET content = NULL, meta_title = NULL, meta_description = NULL"

func (d desk) adminSends(entity string, module changes.Module, who author, id, payload string) map[string]any {
	d.t.Helper()
	admin := changesapplication.NewService(changesinfra.NewStore(d.pool), flaggedApprovers{})
	admin.Register(entity, module)
	sent, err := admin.Submit(context.Background(), changesapplication.SubmitInput{
		EntityType: entity, EntityID: id, Action: changes.ActionUpdate, Payload: json.RawMessage(payload), Actor: who.userID})
	if err != nil {
		d.t.Fatal(err)
	}
	return map[string]any{"change_id": sent.ID, "version": sent.Version}
}

func TestProposeProductLineKeepsTheWholePackage(t *testing.T) {
	d := startDesk(t)
	writer, approver, user := d.hire("admin"), d.hire("admin"), d.hire("user")
	ids := d.seedCatalog()
	create := map[string]any{"type": "product_line", "action": "create", "fields": map[string]any{"brand_id": ids["brand"], "code": d.slug,
		"name": "Dòng", "category_id": ids["category"], "tier_rank": 2, "description": "Tả", "mpn_prefixes": []any{"FT", "RK"}}}
	open := d.propose(user, create)
	d.refuse(user, "propose", "OPEN_EXISTS", create)
	id, _ := d.fullRound(user, approver, map[string]any{"type": "product_line", "action": "create", "change_id": open["change_id"], "version": open["version"],
		"fields": map[string]any{"name": "Dòng hai"}})["entity_id"].(string)
	row := func() string {
		return d.value(`SELECT concat_ws('|', name, brand_id, COALESCE(category_id::text, '-'), code, tier_rank, description, mpn_prefixes::text, deleted_at IS NULL)
			FROM product_lines WHERE id = $1`, id)
	}
	want := func(name, category, description string) {
		t.Helper()
		if want := strings.Join([]string{name, ids["brand"], category, d.slug, "2", description, "{FT,RK}", "t"}, "|"); row() != want {
			t.Errorf("row  = %s\nwant = %s", row(), want)
		}
	}
	want("Dòng hai", ids["category"], "Tả")

	args := func(action string, fields map[string]any) map[string]any {
		out := map[string]any{"type": "product_line", "action": action, "id": id, "expected_updated_at": d.readAt("product_lines", id)}
		if fields != nil {
			out["fields"] = fields
		}
		return out
	}
	if got := asJSON(d.fullRound(user, approver, args("update", map[string]any{"name": "Mới"}))["changed"]); got != `["name"]` {
		t.Errorf("changed = %s", got)
	}
	want("Mới", ids["category"], "Tả")
	d.fullRound(user, approver, args("update", map[string]any{"category_id": ""}))
	want("Mới", "-", "Tả")
	d.fullRound(user, approver, args("update", map[string]any{"category_id": ids["category"]}))

	lines := productapplication.ProductLineChanges{Repo: func(q db.Querier) productdomain.ProductLineRepository {
		return productinfra.NewPostgresProductLineRepository(q)
	}}
	sent := d.adminSends("product_line", lines, user, id, `{"name":"Từ admin","tier_rank":2}`)
	edited := d.fullRound(user, approver, with(args("update", map[string]any{"description": "Tả mới"}), sent))
	if got := asJSON(edited["changed"]); got != `["description","name"]` {
		t.Errorf("changed = %s", got)
	}
	want("Từ admin", ids["category"], "Tả mới")

	d.refuse(user, "propose", "VALIDATION_ERROR", args("update", map[string]any{"code": "khac"}))
	d.refuse(writer, "propose", "CONFLICT", create)
	d.refuse(user, "propose", "FORBIDDEN", args("delete", nil))
	d.fullRound(writer, approver, args("delete", nil))
	d.fullRound(user, approver, args("restore", nil))
	want("Từ admin", ids["category"], "Tả mới")
}

func TestProposeHpPageKeepsItsFilters(t *testing.T) {
	d := startDesk(t)
	writer, approver, user := d.hire("admin"), d.hire("admin"), d.hire("user")
	ids := d.seedCatalog()
	other := d.value("INSERT INTO categories (name, slug) VALUES ('Hai', $1) RETURNING id::text", d.slug+"-hai")
	stored := []string{ids["category"], other}
	slices.Sort(stored)
	slices.Reverse(stored)
	id := d.value(`INSERT INTO hp_pages (name, slug, image_url, order_index, meta_title, meta_description, content, attribute_code, attribute_values, category_ids, brand_ids)
		VALUES ('Gốc', $1, 'https://ngoai.example.org/cu.webp', 4, 'SEO', 'Mô tả', $2, 'hp', '{1 HP,2 HP}', $3::text[]::uuid[], ARRAY[$4::uuid]) RETURNING id::text`,
		d.slug, oldArticle, stored, ids["brand"])
	rest := func() string {
		return d.value("SELECT (to_jsonb(x) - 'name' - 'content' - 'updated_at')::text FROM hp_pages x WHERE id = $1", id)
	}
	before := rest()
	args := func(action string, fields map[string]any) map[string]any {
		out := map[string]any{"type": "hp_page", "action": action, "id": id, "expected_updated_at": d.readAt("hp_pages", id)}
		if fields != nil {
			out["fields"] = fields
		}
		return out
	}
	d.refuse(user, "propose", "NO_CHANGE", args("update", map[string]any{"category_ids": []any{stored[1], strings.ToUpper(stored[0])}}))
	rename := with(args("update", map[string]any{"name": "Mới", "category_ids": []any{stored[1], stored[0]}}), map[string]any{"body_edits": block("delete", 0, "")})
	if got := asJSON(d.fullRound(user, approver, rename)["changed"]); got != `["body","name"]` {
		t.Errorf("changed = %s", got)
	}
	if rest() != before {
		t.Errorf("lost fields:\nwas %s\nnow %s", before, rest())
	}

	d.refuse(user, "propose", "VALIDATION_ERROR", args("update", map[string]any{"attribute_code": "", "category_ids": []any{}, "brand_ids": []any{}}))
	d.refuse(user, "propose", "VALIDATION_ERROR", args("update", map[string]any{"image_url": "https://ngoai.example.org/la.webp"}))
	d.fullRound(user, approver, args("update", map[string]any{"attribute_code": "", "attribute_values": []any{}}))
	if got := d.value("SELECT concat_ws('|', attribute_code IS NULL, cardinality(attribute_values), cardinality(category_ids), cardinality(brand_ids)) FROM hp_pages WHERE id = $1", id); got != "t|0|2|1" {
		t.Errorf("filters = %s", got)
	}
	d.refuse(user, "propose", "FORBIDDEN", args("delete", nil))
	d.fullRound(writer, approver, args("delete", nil))
	d.fullRound(user, approver, args("restore", nil))

	create := func(fields map[string]any) map[string]any {
		return map[string]any{"type": "hp_page", "action": "create", "body": "Thân", "fields": with(map[string]any{"name": "Tạo", "slug": d.slug + "-tao"}, fields)}
	}
	d.refuse(user, "propose", "VALIDATION_ERROR", create(nil))
	d.fullRound(user, approver, create(map[string]any{"brand_ids": []any{ids["brand"]}}))
	if got := d.value("SELECT concat_ws('|', name, brand_ids[1], deleted_at IS NULL) FROM hp_pages WHERE slug = $1", d.slug+"-tao"); got != "Tạo|"+ids["brand"]+"|t" {
		t.Errorf("created = %s", got)
	}
}

func TestProposeCatalogPage(t *testing.T) {
	d := startDesk(t)
	approver, user := d.hire("admin"), d.hire("user")
	d.exec(t, emptyCatalogPage)
	t.Cleanup(func() { d.exec(t, emptyCatalogPage) })
	id := productapplication.CatalogPageID
	args := func(extra map[string]any) map[string]any {
		readAt := d.value(`SELECT to_char(updated_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS.US"Z"') FROM product_catalog_page`)
		return with(map[string]any{"type": "catalog_page", "action": "update", "id": id, "expected_updated_at": readAt}, extra)
	}
	d.fullRound(user, approver, args(map[string]any{"fields": map[string]any{"meta_title": "SEO", "meta_description": "Mô tả"}}))
	d.fullRound(user, approver, args(map[string]any{"body_edits": block("insert_after", -1, "Thân")}))
	d.fullRound(user, approver, args(map[string]any{"fields": map[string]any{"meta_title": ""}}))
	if got := d.value("SELECT concat_ws('|', COALESCE(meta_title, ''), meta_description, content::text) FROM product_catalog_page"); !strings.HasPrefix(got, "|Mô tả|") || !strings.Contains(got, "Thân") {
		t.Errorf("row = %s", got)
	}
	d.refuse(approver, "propose", "VALIDATION_ERROR", args(map[string]any{"action": "delete"}))
	d.refuse(user, "propose", "NOT_FOUND", args(map[string]any{"id": fmt.Sprintf("%s2", id[:35]), "fields": map[string]any{"meta_title": "x"}}))
}
