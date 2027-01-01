package domain

import (
	"strings"

	authdomain "github.com/u-huey/elc-go/internal/auth/domain"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	redirectdomain "github.com/u-huey/elc-go/internal/redirect/domain"
)

const URLType = "url"

var (
	onUpdate  = []string{actionUpdate}
	urlRules  = []WriteRule{{actionUpdate, "url_decision", changes.ActionUpdate, authdomain.CanWriteContent}}
	urlFields = []WriteField{
		{Name: "decision", Kind: "text", Actions: onUpdate, RequiredFor: onUpdate, Options: []string{string(redirectdomain.DecisionGone), string(redirectdomain.DecisionUndo)}},
		{Name: "note", Kind: "text", Actions: onUpdate, Note: "lý do; không gửi thì giữ ghi chú cũ, không xoá trắng được"},
	}
)

const urlNote = "Quyết định 410 cho một đường dẫn; id là đường dẫn, chép nguyên từ find type url. " +
	"gone chỉ cho đường dẫn đang undecided hoặc draft; undo chỉ cho đường dẫn đang có quyết định 410."

func IsItemID(contentType, id string) bool {
	if contentType == URLType {
		return strings.HasPrefix(id, "/")
	}
	return IsID(id)
}

func EntityID(contentType, id string) string {
	if contentType == URLType {
		return redirectdomain.URLDecisionID(id)
	}
	return strings.ToLower(id)
}
