//go:build integration

package presentation_test

import (
	"fmt"
	"strings"
	"testing"

	changes "github.com/u-huey/elc-go/internal/changes/domain"
)

func TestMergeBrandCategoryGroupSendsTheWholeCurrentVersion(t *testing.T) {
	p := newPool(t)
	parent := p.apply("category_group", changes.ActionCreate, "", fmt.Sprintf(`{"name":"Cha","slug":"%s-cha"}`, p.slug)).EntityID
	seo := `"content":{"type":"doc"},"meta_title":"seo","meta_description":"mô tả","is_featured":true,"order_index":4`
	for _, c := range []struct {
		entity, table, extra string
		fields               []string
	}{
		{"brand", "brands", `"logo_url":"logo.webp","warranty_policy":"12 tháng"`, []string{"logo_url", "warranty_policy"}},
		{"category", "categories", fmt.Sprintf(`"group_id":"%s","image_url":"a.webp","is_hidden":true`, parent), []string{"group_id", "image_url", "is_hidden"}},
		{"category_group", "group_categories", `"image_url":"a.webp","is_hidden":true`, []string{"image_url", "is_hidden"}},
	} {
		t.Run(c.entity, func(t *testing.T) {
			p := p
			p.t = t
			sent := append([]string{"name", "slug", "content", "meta_title", "meta_description", "is_featured", "order_index"}, c.fields...)
			columns := strings.Join(sent[1:], "::text, '-'), COALESCE(")
			row := func(id string) string {
				return p.scalar("SELECT concat_ws('|', name, COALESCE("+columns+"::text, '-')) FROM "+c.table+" WHERE id = $1", id)
			}
			name := p.slug + "-" + c.entity

			full := p.apply(c.entity, changes.ActionCreate, "", fmt.Sprintf(`{"name":"%[1]s","slug":"%[1]s",%s,%s}`, name, seo, c.extra)).EntityID
			before := row(full)
			payload := p.merge(c.entity, full, `{"name":"`+name+` mới"}`)
			wantFields(t, payload, sent...)
			p.apply(c.entity, changes.ActionUpdate, full, payload)
			if want := name + " mới" + strings.TrimPrefix(before, name); row(full) != want {
				t.Errorf("want %q\ngot  %q", want, row(full))
			}

			bare := p.apply(c.entity, changes.ActionCreate, "", fmt.Sprintf(`{"name":"%[1]s-trong","slug":"%[1]s-trong"}`, name)).EntityID
			before = row(bare)
			p.apply(c.entity, changes.ActionUpdate, bare, p.merge(c.entity, bare, `{"name":"`+name+` trống"}`))
			if want := name + " trống" + strings.TrimPrefix(before, name+"-trong"); row(bare) != want {
				t.Errorf("empty columns must stay empty:\nwant %q\ngot  %q", want, row(bare))
			}
		})
	}
}
