package domain

import (
	"cmp"
	"encoding/json"
	"net/http"
	"slices"
	"time"

	"github.com/u-huey/elc-go/internal/platform/apperr"
)

type Action string

const (
	ActionCreate    Action = "create"
	ActionUpdate    Action = "update"
	ActionDelete    Action = "delete"
	ActionRestore   Action = "restore"
	ActionArchive   Action = "archive"
	ActionUnarchive Action = "unarchive"
)

type Status string

const (
	StatusPending   Status = "pending"
	StatusRejected  Status = "rejected"
	StatusApplied   Status = "applied"
	StatusWithdrawn Status = "withdrawn"
)

type Via string

const (
	ViaAdmin Via = "admin"
	ViaMCP   Via = "mcp"
)

type Change struct {
	ID              string
	EntityType      string
	EntityID        string
	Action          Action
	Title           string
	Payload         json.RawMessage
	Before          json.RawMessage
	Status          Status
	Version         int
	Authors         []string
	RequestedBy     string
	RequestedByName string
	Via             Via
	DecidedBy       *string
	Reason          string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func fail(status int, code, message string) error {
	return &apperr.AppError{Status: status, Code: code, Message: message}
}

var (
	ErrNotApprover     = fail(http.StatusForbidden, "NOT_APPROVER", "tài khoản không có quyền duyệt")
	ErrSelfApproval    = fail(http.StatusForbidden, "SELF_APPROVAL", "không được duyệt yêu cầu mình đã viết hoặc sửa")
	ErrNotPending      = fail(http.StatusConflict, "NOT_PENDING", "yêu cầu không còn ở trạng thái này")
	ErrVersionMismatch = fail(http.StatusConflict, "VERSION_MISMATCH", "yêu cầu vừa được sửa, tải lại rồi xem lại")
	ErrBaseChanged     = fail(http.StatusConflict, "BASE_CHANGED", "nội dung gốc đã đổi từ lúc gửi, người soạn cần cập nhật yêu cầu")
	ErrStaleBase       = fail(http.StatusConflict, "BASE_CHANGED", "nội dung gốc đã đổi từ lúc đọc, mở lại bản mới rồi gửi lại")
)

type OpenBy string

func (userID OpenBy) Error() string {
	return "open change requested by " + string(userID)
}

func OpenExists(changeID string) error {
	return fail(http.StatusConflict, "OPEN_EXISTS", "nội dung này đang có yêu cầu mở của bạn (change_id "+changeID+"), xem yêu cầu đó rồi gửi kèm đúng change_id và version để sửa")
}

var typesWithoutRestore = []string{"project_type"}

func OverwritesDeleted(entityType, entityID string) error {
	if slices.Contains(typesWithoutRestore, entityType) {
		return apperr.NewValidationError("slug trùng mục đã xoá (id "+entityID+"), tạo mới sẽ ghi đè mục đó: loại này chỉ mở lại được trên trang quản trị, hoặc dùng slug khác", nil)
	}
	return apperr.NewValidationError("slug trùng mục đã xoá (id "+entityID+"), tạo mới sẽ ghi đè mục đó: đề xuất restore mục này, chờ duyệt rồi update, hoặc dùng slug khác", nil)
}

func (c *Change) Open() bool {
	return c.Status == StatusPending || c.Status == StatusRejected
}

func (c *Change) HasAuthor(userID string) bool {
	return slices.Contains(c.Authors, userID)
}

func (c *Change) CheckAuthor(userID string) error {
	if c.HasAuthor(userID) {
		return nil
	}
	return c.openByOther()
}

var typesOnlyRequesterEdits = []string{"redirect_release"}

func (c *Change) CheckRequester(userID string, via Via) error {
	if via != ViaMCP || c.RequestedBy == userID || !slices.Contains(typesOnlyRequesterEdits, c.EntityType) {
		return nil
	}
	return c.openByOther()
}

func (c *Change) openByOther() error {
	return &apperr.AppError{
		Status: http.StatusConflict, Code: "OPEN_BY_OTHER", Err: OpenBy(c.RequestedBy),
		Message: "nội dung này đang có yêu cầu của " + c.RequestedByName + " chờ xử lý, chỉ người soạn sửa được",
	}
}

func (c *Change) AddAuthors(ids ...string) {
	for _, id := range ids {
		if !c.HasAuthor(id) {
			c.Authors = append(c.Authors, id)
		}
	}
}

func (c *Change) Submit(actor string, via Via) {
	c.AddAuthors(actor)
	if via == ViaMCP || c.Via == "" {
		c.Via = cmp.Or(via, ViaAdmin)
	}
	c.Status, c.DecidedBy, c.Reason = StatusPending, nil, ""
	c.Version++
}

func (c *Change) Decide(actor string, version int, status Status) error {
	switch {
	case c.Status != StatusPending:
		return ErrNotPending
	case c.HasAuthor(actor):
		return ErrSelfApproval
	case c.Version != version:
		return ErrVersionMismatch
	}
	c.Status, c.DecidedBy = status, &actor
	return nil
}

func (c *Change) Withdraw(actor string, version int) error {
	if !c.Open() {
		return ErrNotPending
	}
	if !c.HasAuthor(actor) {
		return apperr.NewForbiddenError("chỉ người soạn được rút yêu cầu")
	}
	if version != 0 && c.Version != version {
		return ErrVersionMismatch
	}
	c.Status, c.DecidedBy = StatusWithdrawn, nil
	return nil
}
