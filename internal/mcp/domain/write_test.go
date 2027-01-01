package domain_test

import (
	"errors"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	attributeapplication "github.com/u-huey/elc-go/internal/attribute/application"
	branchapplication "github.com/u-huey/elc-go/internal/branch/application"
	brandapplication "github.com/u-huey/elc-go/internal/brand/application"
	categoryapplication "github.com/u-huey/elc-go/internal/category/application"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	contactapplication "github.com/u-huey/elc-go/internal/contact/application"
	faqapplication "github.com/u-huey/elc-go/internal/faq/application"
	groupapplication "github.com/u-huey/elc-go/internal/group/application"
	hppageapplication "github.com/u-huey/elc-go/internal/hp-page/application"
	"github.com/u-huey/elc-go/internal/mcp/domain"
	newsapplication "github.com/u-huey/elc-go/internal/news/application"
	pagedomain "github.com/u-huey/elc-go/internal/page/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	productapplication "github.com/u-huey/elc-go/internal/product/application"
	projecttypeapplication "github.com/u-huey/elc-go/internal/project-type/application"
	projectapplication "github.com/u-huey/elc-go/internal/project/application"
	serviceapplication "github.com/u-huey/elc-go/internal/service/application"
)

func codeOf(err error) string {
	var appErr *apperr.AppError
	if errors.As(err, &appErr) {
		return appErr.Code
	}
	return ""
}

func TestWhoMayProposeWhat(t *testing.T) {
	everyone, admins := []string{"user", "admin", "super_admin"}, []string{"admin", "super_admin"}
	want := map[string][]string{
		"news create": everyone, "news update": everyone, "news restore": everyone, "news delete": admins,
		"page create": everyone, "page update": everyone, "page restore": everyone, "page delete": admins,
		"service create": everyone, "service update": everyone, "service restore": everyone, "service delete": admins,
		"brand create": everyone, "brand update": everyone, "brand restore": everyone, "brand delete": admins,
		"category create": everyone, "category update": everyone, "category restore": everyone, "category delete": admins,
		"group create": everyone, "group update": everyone, "group restore": everyone, "group delete": admins,
		"attribute create": everyone, "attribute update": everyone, "attribute restore": everyone, "attribute delete": admins,
		"product_line create": everyone, "product_line update": everyone, "product_line restore": everyone, "product_line delete": admins,
		"hp_page create": everyone, "hp_page update": everyone, "hp_page restore": everyone, "hp_page delete": admins,
		"catalog_page update": everyone,
		"project create":      everyone, "project update": everyone, "project restore": everyone, "project delete": admins,
		"project_type create": everyone, "project_type update": everyone, "project_type delete": admins,
		"branch create": everyone, "branch update": everyone, "branch delete": admins,
		"contact create": everyone, "contact update": everyone, "contact delete": admins,
		"url update":      everyone,
		"redirect create": everyone, "redirect update": everyone, "redirect delete": admins, "redirect_release update": admins,
		"faq create": everyone, "faq update": everyone, "faq reorder": everyone, "faq delete": admins,
		"product create": everyone, "product update": everyone, "product archive": everyone, "product unarchive": everyone, "product restore": everyone, "product delete": admins,
	}
	types := append([]string{"", "user", "changes", "upload"}, domain.ContentTypes...)
	for _, role := range []string{"", "member", "user", "admin", "super_admin"} {
		for _, contentType := range types {
			for _, action := range []string{"create", "update", "delete", "restore", "reorder", "archive", "unarchive", "approve", "reject", ""} {
				roles, listed := want[contentType+" "+action]
				_, err := domain.FindWriteRule(contentType, action, role)
				switch {
				case !listed && codeOf(err) != "VALIDATION_ERROR":
					t.Errorf("%s %s %s: want VALIDATION_ERROR, got %v", role, action, contentType, err)
				case listed && slices.Contains(roles, role) != (err == nil):
					t.Errorf("%s %s %s: got %v", role, action, contentType, err)
				case listed && err != nil && codeOf(err) != "FORBIDDEN":
					t.Errorf("%s %s %s: want FORBIDDEN, got %v", role, action, contentType, err)
				case slices.Contains(domain.AllowedActions(contentType, role), action) != (err == nil):
					t.Errorf("%s %s %s: describe and propose disagree", role, action, contentType)
				}
			}
		}
	}
}

var personalFields = []string{"client_name", "client_kind", "client_consent_at", "client_consent_note", "testimonial_quote", "testimonial_author"}

func TestWriteFieldsMatchWhatTheModulesKeep(t *testing.T) {
	for key, request := range map[string]any{
		"news create": newsapplication.CreateNewsRequest{}, "news update": newsapplication.UpdateNewsRequest{},
		"page create": pagedomain.CreatePageInput{}, "page update": pagedomain.CreatePageInput{},
		"service create": serviceapplication.CreateServiceRequest{}, "service update": serviceapplication.UpdateServiceRequest{},
		"brand create": brandapplication.CreateBrandRequest{}, "brand update": brandapplication.UpdateBrandRequest{},
		"category create": categoryapplication.CreateCategoryRequest{}, "category update": categoryapplication.UpdateCategoryRequest{},
		"group create": groupapplication.CreateGroupRequest{}, "group update": groupapplication.UpdateGroupRequest{},
		"attribute create": attributeapplication.CreateAttributeDefinitionRequest{}, "attribute update": attributeapplication.UpdateAttributeDefinitionRequest{},
		"product_line create": productapplication.ProductLineCreate{}, "product_line update": productapplication.ProductLineUpdate{},
		"hp_page create": hppageapplication.CreateHpPageRequest{}, "hp_page update": hppageapplication.UpdateHpPageRequest{},
		"catalog_page update": productapplication.UpdateCatalogPageRequest{},
		"project create":      projectapplication.CreateProjectRequest{}, "project update": projectapplication.UpdateProjectRequest{},
		"project_type create": projecttypeapplication.CreateProjectTypeRequest{}, "project_type update": projecttypeapplication.UpdateProjectTypeRequest{},
		"branch create": branchapplication.CreateBranchRequest{}, "branch update": branchapplication.UpdateBranchRequest{},
		"contact create": contactapplication.CreateContactRequest{}, "contact update": contactapplication.UpdateContactRequest{},
		"faq create": faqapplication.CreateFAQRequest{}, "faq update": faqapplication.UpdateFAQRequest{},
		"product create": productapplication.CreateProductRequest{}, "product update": productapplication.UpdateProductRequest{},
	} {
		contentType, action, _ := strings.Cut(key, " ")
		kept := changes.JSONFields(reflect.TypeOf(request))
		delete(kept, domain.ArticleField(contentType))
		if contentType == "project" {
			delete(kept, "facts")
			maps.Copy(kept, changes.JSONFields(reflect.TypeOf(projectapplication.FactsDTO{})))
			for _, personal := range personalFields {
				delete(kept, personal)
			}
		}
		var described []string
		for _, field := range domain.WriteFields(contentType) {
			if slices.Contains(field.Actions, action) {
				described = append(described, field.Name)
			}
		}
		slices.Sort(described)
		if want := slices.Sorted(maps.Keys(kept)); !slices.Equal(described, want) {
			t.Errorf("%s:\nmodule %v\ntable  %v", key, want, described)
		}
	}
}

func TestCheckFieldsIsStrictAtEveryLevel(t *testing.T) {
	id := "11111111-1111-4111-8111-111111111111"
	list := func(item any) []any { return []any{item} }
	valid := []struct {
		contentType, action string
		sent                map[string]any
	}{
		{"news", "update", map[string]any{"excerpt": "", "images": []any{}, "category_id": "", "order_index": 3.0}},
		{"news", "create", map[string]any{"title": "Tin", "slug": "tin", "images": list(map[string]any{"url": "x", "alt": ""})}},
		{"service", "update", map[string]any{"brief_fields": list(map[string]any{"label": "A", "options": list("b")}), "category_ids": list(id)}},
		{"category", "update", map[string]any{"group_id": "", "image_url": "", "is_hidden": true}},
		{"project", "update", map[string]any{"completed_at": "", "capacity_hp": 2.5, "floors": "", "images": list(map[string]any{"url": "x", "role": "before"})}},
		{"faq", "reorder", map[string]any{"owner_type": "news", "ids": list(id), "expected_ids": list(id)}},
	}
	for _, c := range valid {
		if err := domain.CheckFields(c.contentType, c.action, c.sent); err != nil {
			t.Errorf("%v: %v", c, err)
		}
	}
	bad := []struct {
		contentType, action, field string
		value                      any
	}{
		{"news", "update", "content", map[string]any{}},
		{"news", "update", "Title", "hoa"},
		{"news", "update", "cost_price", 1.0},
		{"news", "update", "deleted_at", ""},
		{"news", "update", "title", nil},
		{"news", "update", "title", 1.0},
		{"news", "update", "title", "a\x00b"},
		{"news", "update", "order_index", 1.5},
		{"news", "update", "order_index", 1e12},
		{"news", "update", "is_published", "true"},
		{"news", "update", "category_id", "urn:uuid:" + id},
		{"news", "create", "category_id", ""},
		{"news", "update", "images", "x"},
		{"news", "update", "images", list("x")},
		{"news", "update", "images", list(map[string]any{"url": "x", "cost_price": 1.0})},
		{"news", "update", "images", list(map[string]any{"url": nil})},
		{"service", "update", "brief_fields", list(map[string]any{"options": list(map[string]any{"cost_price": 1.0})})},
		{"service", "update", "category_ids", list("")},
		{"faq", "update", "owner_id", id},
		{"news", "delete", "title", "x"},
		{"attribute", "update", "code", "ma"},
		{"attribute", "update", "data_type", "text"},
		{"attribute", "update", "slug", "ma"},
		{"attribute", "update", "category_ids", list("")},
		{"category", "create", "group_id", ""},
		{"group", "update", "group_id", id},
		{"brand", "update", "logo_url", 1.0},
		{"brand", "update", "is_hidden", true},
		{"product_line", "update", "brand_id", id},
		{"product_line", "update", "code", "ma"},
		{"product_line", "create", "category_id", ""},
		{"hp_page", "update", "attribute_code", nil},
		{"catalog_page", "update", "slug", "san-pham"},
		{"project", "update", "client_name", "Nguyễn A"},
		{"project", "update", "client_kind", "business"},
		{"project", "create", "testimonial_quote", "Tốt"},
		{"project", "update", "facts", map[string]any{}},
		{"project", "update", "description", map[string]any{}},
		{"project", "update", "completed_at", "2026-13-01"},
		{"project", "update", "completed_at", "2026-01-02T00:00:00Z"},
		{"project", "update", "floors", 1.5},
		{"project", "create", "floors", ""},
		{"project", "update", "categories", list(map[string]any{"category_id": "x", "condition": "new"})},
		{"project_type", "update", "project_ids", []any{}},
		{"product", "update", "category_id", ""},
		{"product", "update", "description", "chữ"},
		{"product", "update", "attribute_values", list(map[string]any{"value_number": "1"})},
		{"product", "update", "attribute_values", list(map[string]any{"cost_price": 1.0})},
		{"product", "update", "variants", list(map[string]any{"mpn": "A", "cost_price": 1.0})},
		{"product", "update", "variants", list(map[string]any{"mpn": "A", "order_index": 1.0})},
		{"product", "update", "variants", list(map[string]any{"mpn": "A", "original_price": -1.0})},
		{"product", "update", "variants", list(map[string]any{"mpn": "A", "original_price": ""})},
		{"product", "update", "variants", list(map[string]any{"mpn": "A", "sale_price": 1.5})},
		{"product", "update", "variants", list(map[string]any{"components": list(map[string]any{"component_index": 1.0})})},
	}
	for _, c := range bad {
		err := domain.CheckFields(c.contentType, c.action, map[string]any{c.field: c.value})
		if codeOf(err) != "VALIDATION_ERROR" || !strings.HasPrefix(err.Error(), c.field) {
			t.Errorf("%s %s %s=%v: got %v", c.action, c.contentType, c.field, c.value, err)
		}
	}
	if err := domain.CheckRequired("news", "create", map[string]any{"title": "Tin"}); codeOf(err) != "VALIDATION_ERROR" {
		t.Errorf("missing slug: %v", err)
	}
}
