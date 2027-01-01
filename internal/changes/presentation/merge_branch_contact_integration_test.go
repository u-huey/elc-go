//go:build integration

package presentation_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	branchpresentation "github.com/u-huey/elc-go/internal/branch/presentation"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	contactpresentation "github.com/u-huey/elc-go/internal/contact/presentation"
)

func TestMergeBranchSendsTheWholeCurrentVersion(t *testing.T) {
	p := newPool(t)
	p.svc.Register(branchpresentation.BranchEntity, branchpresentation.BranchChanges{Repo: branchpresentation.NewBranchStore})
	t.Cleanup(func() {
		_, _ = p.conn.Exec(context.Background(), "DELETE FROM branches WHERE slug LIKE $1", p.slug+"%")
		_, _ = p.conn.Exec(context.Background(), "DELETE FROM urls WHERE path LIKE '/chi-nhanh/' || $1", p.slug+"%")
	})
	id := p.apply("branch", changes.ActionCreate, "", fmt.Sprintf(`{"name":"Kho","name_align":"left","slug":"%s","address":"1 A","phone":"090","email":"kho@example.com",
		"maps_url":"https://maps.google.com/x","maps_embed":"<iframe src=\"https://www.google.com/maps/embed\"></iframe>","province_name":"HCM","ward_name":"Gò Vấp",
		"postal_code":"700000","description":{"type":"doc"},"images":[{"url":"a.webp","alt":"ảnh"}],"is_published":true,"order_index":3,"meta_title":"seo","meta_description":"mô tả"}`, p.slug)).EntityID
	row := func() string {
		return p.scalar(`SELECT concat_ws('|', name, ward_name, name_align, slug, address, phone, email, maps_url, maps_embed, province_name, postal_code,
			description::text, images::text, is_published, order_index, meta_title, meta_description) FROM branches WHERE id = $1`, id)
	}
	before := row()

	payload := p.merge("branch", id, `{"name":"Mới","ward_name":"Tân Bình"}`)
	wantFields(t, payload, "name", "name_align", "slug", "address", "phone", "email", "maps_url", "maps_embed", "province_name", "ward_name",
		"postal_code", "description", "images", "is_published", "order_index", "meta_title", "meta_description")
	p.apply("branch", changes.ActionUpdate, id, payload)
	if want := "Mới|Tân Bình" + strings.TrimPrefix(before, "Kho|Gò Vấp"); row() != want {
		t.Errorf("want %q\ngot  %q", want, row())
	}
}

func TestMergeContactSendsTheWholeCurrentVersion(t *testing.T) {
	p := newPool(t)
	p.svc.Register(contactpresentation.ContactEntity, contactpresentation.ContactChanges{Repo: contactpresentation.NewContactStore})
	t.Cleanup(func() {
		_, _ = p.conn.Exec(context.Background(), "DELETE FROM contacts WHERE value LIKE $1", p.slug+"%")
	})
	id := p.apply("contact", changes.ActionCreate, "", fmt.Sprintf(`{"type":"phone","label":"Bán hàng","value":"%s","is_active":true,"order_index":2}`, p.slug)).EntityID
	row := func() string {
		return p.scalar("SELECT concat_ws('|', COALESCE(label, '-'), type, value, is_active, order_index) FROM contacts WHERE id = $1", id)
	}
	rest := strings.TrimPrefix(row(), "Bán hàng")

	payload := p.merge("contact", id, `{"label":"Kỹ thuật"}`)
	wantFields(t, payload, "type", "label", "value", "is_active", "order_index")
	p.apply("contact", changes.ActionUpdate, id, payload)
	if want := "Kỹ thuật" + rest; row() != want {
		t.Errorf("want %q got %q", want, row())
	}
	p.apply("contact", changes.ActionUpdate, id, p.merge("contact", id, `{"label":null}`))
	if want := "-" + rest; row() != want {
		t.Errorf("explicit clear: want %q got %q", want, row())
	}
}
