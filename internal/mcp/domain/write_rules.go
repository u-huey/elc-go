package domain

import (
	"slices"
	"strings"

	authdomain "github.com/u-huey/elc-go/internal/auth/domain"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
)

const (
	actionCreate    = string(changes.ActionCreate)
	actionUpdate    = string(changes.ActionUpdate)
	actionDelete    = string(changes.ActionDelete)
	actionRestore   = string(changes.ActionRestore)
	actionArchive   = string(changes.ActionArchive)
	actionUnarchive = string(changes.ActionUnarchive)
	ActionReorder   = "reorder"
	TypeRedirect    = "redirect"
	TypeRelease     = "redirect_release"
)

type WriteRule struct {
	Name   string
	Entity string
	Action changes.Action
	allow  func(role string) bool
}

var (
	WritableTypes = []string{"news", "page", "service", "faq", "brand", "category", "group", "attribute", "product_line", "hp_page", "catalog_page", "product", "project", "project_type", "branch", "contact", URLType, TypeRedirect, TypeRelease}
	writeRules    = map[string][]WriteRule{
		"news":      contentRules("news"),
		"page":      contentRules("page"),
		"service":   contentRules("service"),
		"brand":     contentRules("brand"),
		"category":  contentRules("category"),
		"group":     contentRules("category_group"),
		"attribute": contentRules("attribute_definition"),

		"product_line": contentRules("product_line"),
		"hp_page":      contentRules("hp_page"),
		"catalog_page": catalogPageRules,
		"product": append(contentRules("product"),
			WriteRule{actionArchive, "product", changes.ActionArchive, authdomain.CanWriteContent},
			WriteRule{actionUnarchive, "product", changes.ActionUnarchive, authdomain.CanWriteContent}),
		"project":      contentRules("project"),
		"project_type": rulesWithoutRestore("project_type"),
		"branch":       rulesWithoutRestore("branch"),
		"contact":      rulesWithoutRestore("contact"),
		URLType:        urlRules,

		TypeRedirect: {
			{actionCreate, "redirect_draft", changes.ActionCreate, authdomain.CanWriteContent},
			{actionUpdate, "redirect_draft", changes.ActionUpdate, authdomain.CanWriteContent},
			{actionDelete, "redirect_draft", changes.ActionDelete, authdomain.CanDeleteContent},
		},
		TypeRelease: {{actionUpdate, TypeRelease, changes.ActionUpdate, authdomain.CanDeleteContent}},

		"faq": {
			{actionCreate, "faq", changes.ActionCreate, authdomain.CanWriteContent},
			{actionUpdate, "faq", changes.ActionUpdate, authdomain.CanWriteContent},
			{ActionReorder, "faq_order", changes.ActionUpdate, authdomain.CanWriteContent},
			{actionDelete, "faq", changes.ActionDelete, authdomain.CanDeleteContent},
		},
	}
)

func contentRules(entity string) []WriteRule {
	return []WriteRule{
		{actionCreate, entity, changes.ActionCreate, authdomain.CanWriteContent},
		{actionUpdate, entity, changes.ActionUpdate, authdomain.CanWriteContent},
		{actionRestore, entity, changes.ActionRestore, authdomain.CanWriteContent},
		{actionDelete, entity, changes.ActionDelete, authdomain.CanDeleteContent},
	}
}

func rulesWithoutRestore(entity string) []WriteRule {
	return slices.DeleteFunc(contentRules(entity), func(rule WriteRule) bool { return rule.Name == actionRestore })
}

func AllowedActions(contentType, role string) []string {
	var allowed []string
	for _, rule := range writeRules[contentType] {
		if rule.allow(role) {
			allowed = append(allowed, rule.Name)
		}
	}
	return allowed
}

func FindWriteRule(contentType, action, role string) (WriteRule, error) {
	rules, known := writeRules[contentType]
	if !known {
		return WriteRule{}, invalid("type phải là một trong: " + strings.Join(WritableTypes, ", "))
	}
	i := slices.IndexFunc(rules, func(rule WriteRule) bool { return rule.Name == action })
	if i < 0 {
		return WriteRule{}, invalid(contentType + " không có action này, dùng describe để xem")
	}
	if !rules[i].allow(role) {
		return WriteRule{}, apperr.NewForbiddenError("vai của bạn không được đề xuất " + action + " " + contentType)
	}
	return rules[i], nil
}

func WriteEntity(contentType, action string) string {
	for _, rule := range writeRules[contentType] {
		if rule.Name == action {
			return rule.Entity
		}
	}
	return ""
}
