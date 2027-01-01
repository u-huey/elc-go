package application

import (
	"strings"
	"time"
	"unicode/utf8"

	changes "github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/mcp/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
)

const maxBodyRunes = 60_000

type Proposal struct {
	Type              string
	Action            string
	ID                string
	Fields            map[string]any
	Body              string
	BodyEdits         []domain.BodyEdit
	ExpectedUpdatedAt string
	ConfirmName       string
}

func (p Proposal) check(rule domain.WriteRule) (readAt time.Time, err error) {
	creates, reorders := rule.Action == changes.ActionCreate, rule.Name == domain.ActionReorder
	writesBody, editsBody := p.Body != "", len(p.BodyEdits) > 0
	switch {
	case creates && p.ID != "":
		return readAt, invalid("id: create không nhận id")
	case !creates && !domain.IsID(p.ID):
		return readAt, invalid("id: thiếu hoặc sai định dạng")
	case (writesBody || editsBody) && !domain.HasArticle(p.Type):
		return readAt, invalid("body: " + p.Type + " không có bài viết")
	case writesBody && !creates:
		return readAt, invalid("body: chỉ dùng khi create, sửa bài thì dùng body_edits")
	case editsBody && rule.Action != changes.ActionUpdate:
		return readAt, invalid("body_edits: chỉ dùng khi update")
	case utf8.RuneCountInString(p.Body) > maxBodyRunes:
		return readAt, invalid("body: tối đa 60.000 ký tự")
	case (creates || reorders) && p.ExpectedUpdatedAt != "":
		return readAt, invalid("expected_updated_at: " + p.Action + " không nhận trường này")
	case p.ConfirmName != "" && (p.Type != "faq" || rule.Action != changes.ActionDelete):
		return readAt, invalid("confirm_name: chỉ dùng khi delete faq")
	}
	if err := domain.CheckFields(p.Type, p.Action, p.Fields); err != nil {
		return readAt, err
	}
	if err := p.checkNoMasks(); err != nil || creates || reorders {
		return readAt, err
	}
	readAt, err = time.Parse(time.RFC3339Nano, strings.TrimSpace(p.ExpectedUpdatedAt))
	if err != nil {
		return readAt, invalid("expected_updated_at: chép nguyên updated_at từ get")
	}
	return readAt, nil
}

func (p Proposal) checkNoMasks() error {
	for name, value := range p.Fields {
		if err := domain.CheckNoMasks(name, value); err != nil {
			return err
		}
	}
	for _, edit := range p.BodyEdits {
		if err := domain.CheckNoMasks("body_edits", edit.Markdown); err != nil {
			return err
		}
	}
	return domain.CheckNoMasks("body", p.Body)
}

func invalid(message string) error {
	return apperr.NewValidationError(message, nil)
}
