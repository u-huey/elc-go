//go:build integration

package presentation_test

import (
	"strings"
	"testing"
)

func (d desk) seedVariants() seededProduct {
	d.t.Helper()
	p := d.seedProduct()
	d.exec(d.t, `WITH o AS (INSERT INTO product_options (product_id, name) VALUES ($1, 'Màu') RETURNING id)
		INSERT INTO product_option_values (option_id, value, order_index) SELECT o.id, v, n FROM o, unnest(ARRAY['Trắng','Đen']) WITH ORDINALITY AS t(v, n)`, p.id)
	d.exec(d.t, `INSERT INTO product_variant_option_values (variant_id, option_value_id) SELECT v.id, ov.id
		FROM product_variants v JOIN product_options o ON o.product_id = v.product_id JOIN product_option_values ov ON ov.option_id = o.id
		WHERE v.product_id = $1 AND v.mpn LIKE '%-BO' AND ov.value = 'Đen'`, p.id)
	d.exec(d.t, `INSERT INTO product_variant_components (parent_variant_id, component_variant_id, quantity, role) SELECT bo.id, part.id, 2, 'bo-phan'
		FROM product_variants bo, product_variants part WHERE bo.product_id = $1 AND part.product_id = $1 AND bo.mpn LIKE '%-BO' AND part.mpn NOT LIKE '%-BO'`, p.id)
	return p
}

func (p seededProduct) variant(suffix string, extra map[string]any) map[string]any {
	return with(map[string]any{"mpn": p.slug + "-" + suffix}, extra)
}

func (p seededProduct) setVariants(items ...any) map[string]any {
	return p.set(map[string]any{"variants": items})
}

func (d desk) tree(productID string) string {
	d.t.Helper()
	return d.value(`SELECT COALESCE(string_agg(concat_ws('|', replace(v.mpn, $2 || '-', ''), 'vốn=' || COALESCE(v.cost_price::text, 'trống'), v.original_price, COALESCE(v.sale_price::text, '-'),
			v.stock_status, CASE WHEN v.is_default THEN 'mặc định' END, CASE WHEN NOT v.is_standalone THEN 'bộ phận' END, CASE WHEN NOT v.is_active THEN 'ngừng' END,
			(SELECT string_agg(o.name || '=' || ov.value, ',') FROM product_variant_option_values l JOIN product_option_values ov ON ov.id = l.option_value_id
				JOIN product_options o ON o.id = ov.option_id WHERE l.variant_id = v.id),
			(SELECT string_agg(replace(part.mpn, $2 || '-', '') || 'x' || c.quantity || COALESCE(c.role, ''), ',' ORDER BY part.mpn) FROM product_variant_components c
				JOIN product_variants part ON part.id = c.component_variant_id WHERE c.parent_variant_id = v.id)), E'\n' ORDER BY v.order_index), '')
		FROM product_variants v WHERE v.product_id = $1 AND v.deleted_at IS NULL`, productID, d.slug)
}

func (p seededProduct) want(lines ...string) {
	p.t.Helper()
	if got, want := p.tree(p.id), strings.Join(lines, "\n"); got != want {
		p.t.Errorf("variants:\n%s\nwant:\n%s", got, want)
	}
}

const (
	wholeSet = "BO|vốn=7654321|9500000|9000000|in_stock|mặc định|Màu=Đen|LANHx2bo-phan,NONGx2bo-phan"
	indoor   = "LANH|vốn=4000000|0|-|in_stock|bộ phận"
	outdoor  = "NONG|vốn=3000000|0|-|in_stock|bộ phận"
)

func TestProposeVariantsKeepsCostAndTheRestOfTheTree(t *testing.T) {
	d := startDesk(t)
	writer, approver, user := d.hire("admin"), d.hire("admin"), d.hire("user")
	p := d.seedVariants()
	p.want(wholeSet, indoor, outdoor)
	specs := p.specs()

	proposed := d.fullRound(user, approver, p.setVariants(p.variant("BO", map[string]any{"original_price": 9_900_000_000, "sale_price": ""})))
	newSet := strings.Replace(wholeSet, "9500000|9000000", "9900000000|-", 1)
	p.want(newSet, indoor, outdoor)
	if got := p.sentFields(proposed); !strings.Contains(got, "options,") || !strings.Contains(got, "variants") || strings.Contains(got, "attribute_values") {
		t.Errorf("payload = %s", got)
	}
	if got := p.value("SELECT (payload::text LIKE '%cost_price%')::text FROM content_changes WHERE id = $1", proposed["change_id"]); got != "false" {
		t.Error("the payload carries cost_price")
	}

	d.fullRound(user, approver, p.setVariants(
		p.variant("LE", map[string]any{"original_price": 5, "is_active": true, "is_default": true, "option_selections": []any{map[string]any{"option_name": "Màu", "value": "Trắng"}},
			"components": []any{p.variant("NONG", nil)}}),
		p.variant("LANH", map[string]any{"stock_status": "order_from_supplier"})))
	newSet = strings.Replace(newSet, "|mặc định", "", 1)
	indoorOrdered := strings.Replace(indoor, "in_stock", "order_from_supplier", 1)
	p.want(newSet, indoorOrdered, outdoor, "LE|vốn=trống|5|-|in_stock|mặc định|Màu=Trắng|NONGx1")

	d.fullRound(user, approver, p.set(map[string]any{"options": []any{map[string]any{"name": "Màu", "values": []any{"Đen", "Trắng", "Xám"}}}}))
	p.want(newSet, indoorOrdered, outdoor, "LE|vốn=trống|5|-|in_stock|mặc định|Màu=Trắng|NONGx1")

	dropsIndoor := p.setVariants(p.variant("LANH", map[string]any{"remove": true}), p.variant("BO", map[string]any{"components": []any{p.variant("NONG", map[string]any{"quantity": 3})}}))
	d.refuse(user, "propose", "FORBIDDEN", dropsIndoor)
	d.fullRound(writer, approver, dropsIndoor)
	p.want(strings.Replace(newSet, "LANHx2bo-phan,NONGx2bo-phan", "NONGx3", 1), outdoor, "LE|vốn=trống|5|-|in_stock|mặc định|Màu=Trắng|NONGx1")
	if p.specs() != specs {
		t.Errorf("specs = %s, want %s", p.specs(), specs)
	}
}

func TestEditingAnOpenRequestKeepsTheCostAnAdminSent(t *testing.T) {
	d := startDesk(t)
	approver, user := d.hire("admin"), d.hire("user")
	p := d.seedVariants()
	open := d.propose(user, p.setVariants(p.variant("BO", map[string]any{"original_price": 100})))
	d.exec(t, "UPDATE content_changes SET payload = jsonb_set(payload, '{variants,0,cost_price}', '55') WHERE id = $1", open["change_id"])

	edited := d.propose(user, with(p.setVariants(p.variant("BO", map[string]any{"sale_price": 90})), editing(open, nil)))
	edited = d.propose(user, with(p.set(map[string]any{"name": "Máy mới"}), editing(edited, nil)))
	result, err := callWrite(user.session, "changes", map[string]any{"id": open["change_id"]})
	if err != nil || result.IsError || strings.Contains(asJSON(result.StructuredContent), "cost_price") {
		t.Errorf("changes: %v %s", err, asJSON(result.StructuredContent))
	}
	d.mustApprove(approver, edited)
	p.want(strings.Replace(wholeSet, "vốn=7654321|9500000|9000000", "vốn=55|100|90", 1), indoor, outdoor)
}

func TestReaddingAVariantInAnOpenRequestRestoresIt(t *testing.T) {
	d := startDesk(t)
	writer, approver := d.hire("admin"), d.hire("admin")
	p := d.seedVariants()
	d.exec(t, "UPDATE product_variants SET sku = 'SKU-' || mpn WHERE product_id = $1", p.id)
	rows := func() string {
		return p.value("SELECT string_agg(concat_ws('|', mpn, sku, is_standalone, is_default, order_index), ' ' ORDER BY order_index) FROM product_variants WHERE product_id = $1", p.id)
	}
	was := rows()
	onlyOutdoor := p.variant("BO", map[string]any{"components": []any{p.variant("NONG", nil)}})
	open := d.propose(writer, p.set(map[string]any{"name": "Máy mới", "variants": []any{p.variant("LANH", map[string]any{"remove": true}), onlyOutdoor}}))
	d.refuse(writer, "propose", "VALIDATION_ERROR", with(p.setVariants(p.variant("lanh", map[string]any{"original_price": 1, "is_active": true})), editing(open, nil)))
	edited := d.propose(writer, with(p.setVariants(p.variant("LANH", map[string]any{"stock_status": "order_from_supplier"})), editing(open, nil)))
	d.mustApprove(approver, edited)
	if got := rows(); got != was {
		t.Errorf("rows:\nwas %s\nnow %s", was, got)
	}
	p.want(strings.Replace(wholeSet, "LANHx2bo-phan,NONGx2bo-phan", "NONGx1", 1), strings.Replace(indoor, "in_stock", "order_from_supplier", 1), outdoor)
}

func TestReaddingTheOldDefaultKeepsTheNewOne(t *testing.T) {
	d := startDesk(t)
	writer, approver := d.hire("admin"), d.hire("admin")
	p := d.seedVariants()
	open := d.propose(writer, p.setVariants(p.variant("BO", map[string]any{"remove": true}),
		p.variant("MOI", map[string]any{"original_price": 5, "is_active": true, "is_default": true})))
	edited := d.propose(writer, with(p.setVariants(p.variant("BO", map[string]any{"sale_price": 90})), editing(open, nil)))
	d.mustApprove(approver, edited)
	p.want(strings.Replace(strings.Replace(wholeSet, "9000000", "90", 1), "|mặc định", "", 1), indoor, outdoor, "MOI|vốn=trống|5|-|in_stock|mặc định")
}

func TestRevertingVariantsInAnOpenRequestLeavesTheTreeAlone(t *testing.T) {
	d := startDesk(t)
	approver, user := d.hire("admin"), d.hire("user")
	p := d.seedVariants()
	rows := p.variants()
	open := d.propose(user, p.set(map[string]any{"name": "Máy mới", "variants": []any{p.variant("BO", map[string]any{"original_price": 100})}}))
	edited := d.propose(user, with(p.setVariants(p.variant("BO", map[string]any{"original_price": 9500000})), editing(open, nil)))
	d.mustApprove(approver, edited)
	if p.variants() != rows {
		t.Errorf("variants rewritten:\nwas %s\nnow %s", rows, p.variants())
	}
}

func TestCreateArchiveAndReopenAProduct(t *testing.T) {
	d := startDesk(t)
	writer, approver, user := d.hire("admin"), d.hire("admin"), d.hire("user")
	p := d.seedVariants()
	fields := map[string]any{"name": "Máy tạo", "slug": d.slug + "-tao", "category_id": d.value("SELECT category_id::text FROM products WHERE id = $1", p.id),
		"brand_id":         d.value("SELECT brand_id::text FROM products WHERE id = $1", p.id),
		"attribute_values": []any{p.spec("hp", map[string]any{"value_number": 3})}, "options": []any{map[string]any{"name": "Màu", "values": []any{"Đen"}}},
		"variants": []any{
			p.variant("T1", map[string]any{"original_price": 10, "is_active": true, "option_selections": []any{map[string]any{"option_name": "Màu", "value": "Đen"}}, "components": []any{p.variant("T2", nil)}}),
			p.variant("T2", map[string]any{"original_price": 0, "is_active": false, "is_component_only": true})}}
	create := map[string]any{"type": "product", "action": "create", "body": "Thân bài", "fields": fields}
	open := d.propose(user, create)
	d.refuse(user, "propose", "OPEN_EXISTS", create)
	edit := map[string]any{"type": "product", "action": "create", "fields": map[string]any{"variants": []any{p.variant("T2", map[string]any{"original_price": 7})}}}
	created := d.fullRound(user, approver, with(edit, editing(open, nil)))
	id, _ := created["entity_id"].(string)
	if got, want := d.tree(id), "T1|vốn=trống|10|-|in_stock|mặc định|Màu=Đen|T2x1\nT2|vốn=trống|7|-|in_stock|bộ phận|ngừng"; got != want {
		t.Errorf("created:\n%s\nwant:\n%s", got, want)
	}
	if got := d.value("SELECT concat_ws('|', name, status, description::text LIKE '%Thân bài%') FROM products WHERE id = $1", id); got != "Máy tạo|published|t" {
		t.Errorf("created = %s", got)
	}

	d.refuse(writer, "propose", "VALIDATION_ERROR", p.args("unarchive", nil))
	d.fullRound(user, approver, p.args("archive", nil))
	if got := d.value("SELECT status::text FROM products WHERE id = $1", p.id); got != "archived" {
		t.Errorf("status = %s", got)
	}
	found, err := callWrite(user.session, "find", map[string]any{"type": "product", "status": "archived", "query": "Máy gốc"})
	if err != nil || found.IsError || !strings.Contains(asJSON(found.StructuredContent), p.id) {
		t.Errorf("find archived: %v %s", err, textOf(found))
	}
	d.fullRound(user, approver, p.args("unarchive", nil))
	p.want(wholeSet, indoor, outdoor)
}

func TestProposeVariantRefusals(t *testing.T) {
	d := startDesk(t)
	writer := d.hire("admin")
	p := d.seedVariants()
	price := map[string]any{"original_price": 1, "is_active": true}
	remove := map[string]any{"remove": true}
	part := func(suffix string) map[string]any {
		return map[string]any{"components": []any{p.variant(suffix, nil)}}
	}
	for name, c := range map[string]struct {
		code string
		args map[string]any
	}{
		"discount below 0":         {"VALIDATION_ERROR", p.setVariants(p.variant("BO", map[string]any{"discount_percent": -1}))},
		"discount above 100":       {"VALIDATION_ERROR", p.setVariants(p.variant("BO", map[string]any{"discount_percent": 101}))},
		"negative weight":          {"VALIDATION_ERROR", p.setVariants(p.variant("BO", map[string]any{"weight": -1}))},
		"mpn differs only in case": {"VALIDATION_ERROR", p.setVariants(p.variant("bo", price))},
		"two mpn differ in case":   {"VALIDATION_ERROR", p.setVariants(p.variant("MOI", price), p.variant("moi", price))},
		"cost_price":               {"VALIDATION_ERROR", p.setVariants(p.variant("BO", map[string]any{"cost_price": 1}))},
		"same values":              {"NO_CHANGE", p.setVariants(p.variant("BO", map[string]any{"original_price": 9500000, "gtin": "", "components": []any{p.variant("NONG", map[string]any{"quantity": 2, "role": "bo-phan"}), p.variant("LANH", map[string]any{"quantity": 2, "role": "bo-phan"})}}))},
		"same options":             {"NO_CHANGE", p.set(map[string]any{"options": []any{map[string]any{"name": "Màu", "values": []any{"Trắng", "Đen"}}}})},
		"no mpn":                   {"VALIDATION_ERROR", p.setVariants(price)},
		"padded mpn":               {"VALIDATION_ERROR", p.setVariants(p.variant("BO ", price))},
		"same mpn twice":           {"VALIDATION_ERROR", p.setVariants(p.variant("BO", price), p.variant("BO", price))},
		"new without price":        {"VALIDATION_ERROR", p.setVariants(p.variant("MOI", map[string]any{"is_active": true}))},
		"new without is_active":    {"VALIDATION_ERROR", p.setVariants(p.variant("MOI", map[string]any{"original_price": 1}))},
		"remove an unknown one":    {"VALIDATION_ERROR", p.setVariants(p.variant("MOI", remove))},
		"remove with a price":      {"VALIDATION_ERROR", p.setVariants(p.variant("BO", with(remove, price)))},
		"remove a part in use":     {"VALIDATION_ERROR", p.setVariants(p.variant("LANH", remove))},
		"remove the default":       {"VALIDATION_ERROR", p.setVariants(p.variant("BO", remove))},
		"unset the default":        {"VALIDATION_ERROR", p.setVariants(p.variant("BO", map[string]any{"is_default": false}))},
		"two defaults":             {"VALIDATION_ERROR", p.setVariants(p.variant("BO", map[string]any{"is_default": true}), p.variant("MOI", with(price, map[string]any{"is_default": true})))},
		"a part as the default":    {"VALIDATION_ERROR", p.setVariants(p.variant("LANH", map[string]any{"is_default": true}))},
		"blank sku":                {"VALIDATION_ERROR", p.setVariants(p.variant("BO", map[string]any{"sku": ""}))},
		"bad stock_status":         {"VALIDATION_ERROR", p.setVariants(p.variant("BO", map[string]any{"stock_status": "còn"}))},
		"unknown option value":     {"VALIDATION_ERROR", p.setVariants(p.variant("BO", map[string]any{"option_selections": []any{map[string]any{"option_name": "Màu", "value": "Tím"}}}))},
		"drop an option in use":    {"VALIDATION_ERROR", p.set(map[string]any{"options": []any{}})},
		"unknown part":             {"VALIDATION_ERROR", p.setVariants(p.variant("BO", part("MOI")))},
		"itself as a part":         {"VALIDATION_ERROR", p.setVariants(p.variant("BO", part("BO")))},
		"taken sku":                {"CONFLICT", p.setVariants(p.variant("BO", map[string]any{"sku": d.slug + "-LANH"}))},
		"create without variants":  {"VALIDATION_ERROR", map[string]any{"type": "product", "action": "create", "fields": map[string]any{"name": "X", "slug": d.slug + "-x", "category_id": p.attributes["hp"], "brand_id": p.attributes["hp"]}}},
	} {
		t.Run(name, func(t *testing.T) {
			d := d
			d.t = t
			d.refuse(writer, "propose", c.code, c.args)
		})
	}
}
