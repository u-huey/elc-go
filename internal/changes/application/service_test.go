package application

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"testing"
	"time"

	"github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
)

type memory struct {
	changes map[string]domain.Change
	items   map[string]string
}

func (m *memory) InTx(ctx context.Context, fn func(domain.Repository, db.Querier) error) error {
	changes, items := maps.Clone(m.changes), maps.Clone(m.items)
	err := fn(m, nil)
	if err != nil {
		m.changes, m.items = changes, items
	}
	return err
}

func (m *memory) Read() domain.Repository { return m }

func (m *memory) Get(_ context.Context, id string, _ bool) (*domain.Change, error) {
	c, ok := m.changes[id]
	if !ok {
		return nil, nil
	}
	return &c, nil
}

func (m *memory) LockOpen(_ context.Context, entityType, entityID string) (*domain.Change, error) {
	for _, c := range m.changes {
		if c.EntityType == entityType && c.EntityID == entityID && c.Open() {
			return &c, nil
		}
	}
	return nil, nil
}

func (m *memory) Save(_ context.Context, c *domain.Change) error {
	if c.ID == "" {
		c.ID = fmt.Sprintf("change-%d", len(m.changes)+1)
	}
	m.changes[c.ID] = *c
	return nil
}

func (m *memory) LockAuthor(context.Context, string) error { return nil }

func (m *memory) MCPUsage(context.Context, string) (domain.MCPUsage, error) {
	return domain.MCPUsage{}, nil
}

func (m *memory) CountDraftWrite(context.Context, string) error { return nil }

func (m *memory) OpenRequest(context.Context, string, string) (id, requestedBy string, err error) {
	return "", "", nil
}

func (m *memory) OpenCreateLike(context.Context, string, string, map[string]string, string) (string, error) {
	return "", nil
}

func (m *memory) AddEvent(context.Context, string, domain.Event) error { return nil }

func (m *memory) Events(context.Context, string) ([]domain.Event, error) { return nil, nil }

func (m *memory) List(context.Context, domain.Filter) ([]*domain.Change, int, error) {
	return nil, 0, nil
}

func (m *memory) Snapshot(_ context.Context, _ db.Querier, id string) (*domain.Snapshot, error) {
	v, ok := m.items[id]
	if !ok {
		return nil, nil
	}
	data, _ := json.Marshal(map[string]string{"name": v})
	return &domain.Snapshot{Title: v, Data: data}, nil
}

func (m *memory) Apply(_ context.Context, _ db.Querier, _ domain.Action, id string, payload json.RawMessage) error {
	var name string
	if err := json.Unmarshal(payload, &name); err != nil {
		return apperr.NewValidationError("tên không hợp lệ", nil)
	}
	for other, v := range m.items {
		if v == name && other != id {
			return apperr.NewConflictError("trùng tên")
		}
	}
	m.items[id] = name
	return nil
}

type approvers map[string]bool

func (a approvers) CanApprove(_ context.Context, id string) (bool, error) { return a[id], nil }

func newService() (*Service, *memory) {
	m := &memory{changes: map[string]domain.Change{}, items: map[string]string{"e1": "cũ"}}
	s := NewService(m, approvers{"author": true, "editor": true, "boss": true})
	s.Register("thing", m)
	return s, m
}

func submit(t *testing.T, s *Service, actor, name string) *domain.Change {
	t.Helper()
	payload, _ := json.Marshal(name)
	c, err := s.Submit(context.Background(), SubmitInput{EntityType: "thing", EntityID: "e1", Action: domain.ActionUpdate, Payload: payload, Actor: actor})
	if err != nil {
		t.Fatalf("submit: %v", err)
	}
	return c
}

func code(err error) string {
	var appErr *apperr.AppError
	if errors.As(err, &appErr) {
		return appErr.Code
	}
	return ""
}

func TestSubmit_DoesNotTouchContent(t *testing.T) {
	s, m := newService()
	c := submit(t, s, "author", "mới")
	if m.items["e1"] != "cũ" || c.Status != domain.StatusPending || c.Version != 1 || c.Title != "mới" {
		t.Fatalf("got %+v, item %q", c, m.items["e1"])
	}
}

func TestApprove_Rules(t *testing.T) {
	ctx := context.Background()
	s, m := newService()
	c := submit(t, s, "author", "mới")
	c.Authors = append(c.Authors, "editor")
	m.changes[c.ID] = *c
	c = submit(t, s, "editor", "mới hơn")
	if c.Version != 2 || len(c.Authors) != 2 || c.RequestedBy != "author" {
		t.Fatalf("overwrite: %+v", c)
	}
	for actor, want := range map[string]string{"author": "SELF_APPROVAL", "editor": "SELF_APPROVAL", "nobody": "NOT_APPROVER"} {
		if _, err := s.Approve(ctx, c.ID, actor, c.Version); code(err) != want {
			t.Errorf("%s: want %s, got %v", actor, want, err)
		}
	}
	if _, err := s.Approve(ctx, c.ID, "boss", 1); code(err) != "VERSION_MISMATCH" {
		t.Errorf("stale version: got %v", err)
	}
	got, err := s.Approve(ctx, c.ID, "boss", 2)
	if err != nil || got.Status != domain.StatusApplied || m.items["e1"] != "mới hơn" {
		t.Fatalf("approve: %v %+v", err, got)
	}
	if _, err := s.Approve(ctx, c.ID, "boss", 2); code(err) != "NOT_PENDING" {
		t.Errorf("approving twice: got %v", err)
	}
}

func TestOpenChange_OnlyAuthorsOverwrite(t *testing.T) {
	ctx := context.Background()
	s, m := newService()
	c := submit(t, s, "author", "mới")
	payload, _ := json.Marshal("của người khác")
	in := SubmitInput{EntityType: "thing", EntityID: "e1", Action: domain.ActionUpdate, Payload: payload, Actor: "editor"}
	if _, err := s.Submit(ctx, in); code(err) != "OPEN_BY_OTHER" {
		t.Errorf("submit: got %v", err)
	}
	if _, err := s.Edit(ctx, c.ID, "editor", c.Version, payload); code(err) != "OPEN_BY_OTHER" {
		t.Errorf("edit: got %v", err)
	}
	if got := m.changes[c.ID]; got.Version != 1 || string(got.Payload) != `"mới"` || len(got.Authors) != 1 {
		t.Errorf("overwritten: %+v", got)
	}
}

type based struct {
	*memory
	data string
}

func (b *based) Snapshot(ctx context.Context, q db.Querier, id string) (*domain.Snapshot, error) {
	s, err := b.memory.Snapshot(ctx, q, id)
	if s != nil {
		s.Data = json.RawMessage(b.data)
	}
	return s, err
}

func TestSubmit_Guard(t *testing.T) {
	const dated, ordered = `{"updated_at":"2027-01-01T08:00:00.123456Z"}`, `{"items":[{"id":"a"},{"id":"b"}]}`
	read := time.Date(2027, 1, 1, 15, 0, 0, 123456000, time.FixedZone("ICT", 7*60*60))
	fresh := Guard{ExpectedUpdatedAt: read}
	edit := func(id string, version int) Guard {
		return Guard{ChangeID: id, Version: version, ExpectedUpdatedAt: read}
	}
	for _, tc := range []struct {
		name, base, actor string
		open              bool
		action            domain.Action
		guard             Guard
		want              string
	}{
		{"fresh base", dated, "author", false, domain.ActionUpdate, fresh, ""},
		{"no expected_updated_at", dated, "author", false, domain.ActionUpdate, Guard{}, "VALIDATION_ERROR"},
		{"stale base", dated, "author", false, domain.ActionUpdate, Guard{ExpectedUpdatedAt: read.Add(-time.Microsecond)}, "BASE_CHANGED"},
		{"same order", ordered, "author", false, domain.ActionUpdate, Guard{ExpectedIDs: []string{"a", "b"}}, ""},
		{"no expected_ids", ordered, "author", false, domain.ActionUpdate, fresh, "VALIDATION_ERROR"},
		{"stale order", ordered, "author", false, domain.ActionUpdate, Guard{ExpectedIDs: []string{"b", "a"}}, "BASE_CHANGED"},
		{"base cannot be checked", `{"name":"cũ"}`, "author", false, domain.ActionUpdate, fresh, "VALIDATION_ERROR"},
		{"create", dated, "author", false, domain.ActionCreate, Guard{}, ""},
		{"open, no change_id", dated, "author", true, domain.ActionUpdate, fresh, "OPEN_EXISTS"},
		{"open by other", dated, "editor", true, domain.ActionUpdate, fresh, "OPEN_BY_OTHER"},
		{"edit", dated, "author", true, domain.ActionUpdate, edit("change-1", 1), ""},
		{"edit old version", dated, "author", true, domain.ActionUpdate, edit("change-1", 9), "VERSION_MISMATCH"},
		{"edit unknown", dated, "author", true, domain.ActionUpdate, edit("change-9", 1), "NOT_FOUND"},
		{"edit of other", dated, "editor", true, domain.ActionUpdate, edit("change-1", 1), "NOT_FOUND"},
		{"edit other action", dated, "author", true, domain.ActionDelete, edit("change-1", 1), "VALIDATION_ERROR"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, m := newService()
			s.Register("thing", &based{m, tc.base})
			if tc.open {
				submit(t, s, "author", "đang mở")
			}
			_, err := s.Submit(context.Background(), SubmitInput{EntityType: "thing", EntityID: "e1", Action: tc.action,
				Payload: json.RawMessage(`"mới"`), Actor: tc.actor, Guard: &tc.guard})
			if code(err) != tc.want || (tc.want == "" && err != nil) {
				t.Fatalf("want %q, got %v", tc.want, err)
			}
			if got := m.changes["change-1"]; tc.open && tc.want != "" && (got.Version != 1 || string(got.Payload) != `"đang mở"`) {
				t.Errorf("overwritten: %+v", got)
			}
		})
	}
}

func TestSubmit_GuardEditsCreateInPlace(t *testing.T) {
	ctx := context.Background()
	s, m := newService()
	in := SubmitInput{EntityType: "thing", Action: domain.ActionCreate, Payload: json.RawMessage(`"bài mới"`), Actor: "author", Guard: &Guard{}}
	first, err := s.Submit(ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	in.Payload, in.Guard = json.RawMessage(`"bài sửa"`), &Guard{ChangeID: first.ID, Version: 1}
	got, err := s.Submit(ctx, in)
	if err != nil || got.ID != first.ID || got.EntityID != first.EntityID || got.Version != 2 || len(m.changes) != 1 {
		t.Fatalf("edit create: %v %+v", err, got)
	}
	if _, err := s.Withdraw(ctx, first.ID, "author", 2, domain.ViaMCP); err != nil {
		t.Fatal(err)
	}
	in.Guard.Version = 2
	if _, err := s.Submit(ctx, in); code(err) != "NOT_PENDING" || len(m.changes) != 1 {
		t.Errorf("closed request: %v", err)
	}
}

type drafted struct {
	*memory
	writers []string
}

func (d *drafted) Contributors(context.Context, db.Querier, string) ([]string, error) {
	return d.writers, nil
}

func TestOpenChange_LaterContributorMayOverwrite(t *testing.T) {
	ctx := context.Background()
	s, m := newService()
	d := &drafted{memory: m}
	s.Register("thing", d)
	c := submit(t, s, "author", "mới")
	d.writers = []string{"editor"}
	got := submit(t, s, "editor", "thêm dòng")
	if got.ID != c.ID || !got.HasAuthor("editor") {
		t.Fatalf("submit: %+v", got)
	}
	d.writers = []string{"third"}
	payload, _ := json.Marshal("sửa")
	if _, err := s.Edit(ctx, c.ID, "third", got.Version, payload); err != nil {
		t.Fatalf("edit: %v", err)
	}
}

func TestApprove_BaseChanged(t *testing.T) {
	s, m := newService()
	c := submit(t, s, "author", "mới")
	m.items["e1"] = "ai đó sửa thẳng"
	if _, err := s.Approve(context.Background(), c.ID, "boss", 1); code(err) != "BASE_CHANGED" {
		t.Fatalf("got %v", err)
	}
	if m.changes[c.ID].Status != domain.StatusPending {
		t.Error("must stay pending")
	}
	payload, _ := json.Marshal("cập nhật")
	c, err := s.Edit(context.Background(), c.ID, "author", 1, payload)
	if err != nil {
		t.Fatalf("edit: %v", err)
	}
	if _, err := s.Approve(context.Background(), c.ID, "boss", 2); err != nil {
		t.Fatalf("approve after refresh: %v", err)
	}
}

func TestApprove_ApplyFailureKeepsPending(t *testing.T) {
	s, m := newService()
	c := submit(t, s, "author", "mới")
	m.items["e2"] = "mới"
	if _, err := s.Approve(context.Background(), c.ID, "boss", 1); code(err) != "APPLY_FAILED" {
		t.Fatalf("got %v", err)
	}
	if m.changes[c.ID].Status != domain.StatusPending || m.items["e1"] != "cũ" {
		t.Errorf("not rolled back: %+v %q", m.changes[c.ID], m.items["e1"])
	}
}

func TestRejectResubmitWithdraw(t *testing.T) {
	ctx := context.Background()
	s, _ := newService()
	c := submit(t, s, "author", "mới")
	if _, err := s.Reject(ctx, c.ID, "boss", 1, "  "); code(err) != "VALIDATION_ERROR" {
		t.Errorf("empty reason: %v", err)
	}
	if _, err := s.Reject(ctx, c.ID, "author", 1, "tự trả"); code(err) != "SELF_APPROVAL" {
		t.Errorf("self reject: %v", err)
	}
	got, err := s.Reject(ctx, c.ID, "boss", 1, "sai tên")
	if err != nil || got.Status != domain.StatusRejected {
		t.Fatalf("reject: %v", err)
	}
	got = submit(t, s, "author", "sửa lại")
	if got.ID != c.ID || got.Status != domain.StatusPending || got.Version != 2 || got.DecidedBy != nil {
		t.Fatalf("resubmit: %+v", got)
	}
	if _, err := s.Withdraw(ctx, c.ID, "boss", 0, domain.ViaMCP); code(err) != "FORBIDDEN" {
		t.Errorf("non author withdraw: %v", err)
	}
	if _, err := s.Withdraw(ctx, c.ID, "author", 1, domain.ViaMCP); code(err) != "VERSION_MISMATCH" {
		t.Errorf("stale withdraw: %v", err)
	}
	if got, err = s.Withdraw(ctx, c.ID, "author", 2, domain.ViaMCP); err != nil || got.Status != domain.StatusWithdrawn {
		t.Fatalf("withdraw: %v", err)
	}
}

func TestVisibility(t *testing.T) {
	ctx := context.Background()
	s, _ := newService()
	c := submit(t, s, "author", "mới")
	if _, err := s.Get(ctx, c.ID, "nobody"); code(err) != "FORBIDDEN" {
		t.Errorf("detail: %v", err)
	}
	if _, _, err := s.List(ctx, "nobody", domain.Filter{}); code(err) != "FORBIDDEN" {
		t.Errorf("whole queue: %v", err)
	}
	for _, f := range []domain.Filter{{Author: "nobody"}, {EntityType: "thing", EntityID: "e1"}} {
		if _, _, err := s.List(ctx, "nobody", f); err != nil {
			t.Errorf("%+v: %v", f, err)
		}
	}
}
