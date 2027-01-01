package application

import (
	"context"
	"net/http"
	"slices"
	"time"

	changes "github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/mcp/domain"
	"github.com/u-huey/elc-go/internal/mcp/infrastructure"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
	redirectapplication "github.com/u-huey/elc-go/internal/redirect/application"
	redirectdomain "github.com/u-huey/elc-go/internal/redirect/domain"
	redirect "github.com/u-huey/elc-go/internal/redirect/presentation"
)

type RedirectEdit struct {
	Action   changes.Action
	ID       string
	FromPath string
	ToPath   *string
	Note     *string
	IsActive *bool
	ReadAt   time.Time
}

type DraftedRedirect struct {
	ID       string
	FromPath string
	ToPath   string
	Changed  []string
}

func (p Proposer) DraftRedirect(ctx context.Context, actor string, in RedirectEdit) (out DraftedRedirect, err error) {
	if in.Action == changes.ActionCreate {
		if err := domain.CheckRedirectFrom(in.FromPath); err != nil {
			return out, err
		}
	}
	if in.ToPath != nil {
		if err := domain.CheckRedirectTo(*in.ToPath); err != nil {
			return out, err
		}
	}
	err = p.Changes.WriteDraft(ctx, actor, func(repo changes.Repository, q db.Querier) error {
		store := redirect.NewReleaseStore(q)
		if err := store.LockRelease(ctx); err != nil {
			return err
		}
		if err := checkNoOpenRelease(ctx, repo, actor); err != nil {
			return err
		}
		row, err := findRedirectRow(ctx, store, in)
		if err != nil {
			return err
		}
		if err := row.check(ctx, q, actor, in); err != nil {
			return err
		}
		if err := row.checkUnicodeForms(ctx, q, in); err != nil {
			return err
		}
		written, err := row.write(ctx, store, actor, in)
		if err != nil {
			return err
		}
		out = DraftedRedirect{ID: row.id(), FromPath: written.FromPath, ToPath: written.ToPath, Changed: row.changed(written)}
		if len(out.Changed) == 0 {
			return errNoChange
		}
		return store.MarkDraftMCP(ctx, written.FromPath)
	})
	if err != nil {
		return DraftedRedirect{}, Explain(ctx, p.DB, err)
	}
	return out, nil
}

func checkNoOpenRelease(ctx context.Context, repo changes.Repository, actor string) error {
	id, requestedBy, err := repo.OpenRequest(ctx, redirect.ReleaseEntity, redirect.ReleaseID)
	switch {
	case err != nil || id == "":
		return err
	case requestedBy != actor:
		return changes.OpenBy(requestedBy)
	}
	return openExists("nháp đang có yêu cầu đưa lên của bạn (change_id " + id + "), rút yêu cầu đó rồi mới sửa nháp")
}

type redirectRow struct {
	path  string
	live  *redirectdomain.Redirect
	draft *redirectdomain.Draft
}

func findRedirectRow(ctx context.Context, store redirect.ReleaseStore, in RedirectEdit) (row redirectRow, err error) {
	if in.Action == changes.ActionCreate {
		if row.path, err = redirectdomain.NormalizePath(in.FromPath); err != nil {
			return row, err
		}
		row.live, err = store.GetByFrom(ctx, row.path)
	} else if row.live, err = store.GetByID(ctx, in.ID); row.live != nil {
		row.path = row.live.FromPath()
	}
	if err != nil {
		return row, err
	}
	drafts, err := store.ListDrafts(ctx)
	if err != nil {
		return row, err
	}
	for i, d := range drafts {
		if d.FromPath == row.path || row.path == "" && redirectdomain.URLDecisionID(d.FromPath) == in.ID {
			row.draft = &drafts[i]
		}
	}
	if row.path != "" || row.draft == nil {
		return row, nil
	}
	row.path = row.draft.FromPath
	row.live, err = store.GetByFrom(ctx, row.path)
	return row, err
}

func (r redirectRow) id() string {
	if r.live != nil {
		return r.live.ID()
	}
	return redirectdomain.URLDecisionID(r.path)
}

func (r redirectRow) check(ctx context.Context, q db.Querier, actor string, in RedirectEdit) error {
	if r.draft != nil {
		holders := slices.DeleteFunc(append([]string{r.draft.DraftedBy}, r.draft.Authors...), func(id string) bool { return id == actor })
		if len(holders) > 0 {
			return heldBy(ctx, q, holders[0], "dòng nháp này có phần của ")
		}
	}
	creates := in.Action == changes.ActionCreate
	switch {
	case creates && r.draft != nil:
		return openExists("đường dẫn này đã có dòng nháp của bạn (id " + r.id() + "), dùng update")
	case creates && r.live != nil:
		return apperr.NewConflictError("đã có chuyển hướng cho đường dẫn này (id " + r.id() + "), dùng update")
	case creates:
		return nil
	case r.live == nil && r.draft == nil || r.id() != in.ID:
		return apperr.NewNotFoundError("chuyển hướng")
	case !r.readAt().Equal(in.ReadAt):
		return changes.ErrStaleBase
	case r.live == nil && in.Action == changes.ActionDelete:
		return invalid("dòng nháp này chưa có chuyển hướng đang chạy để xoá: bỏ dòng trên trang quản trị")
	case r.live == nil && in.IsActive != nil:
		return invalid("is_active: chỉ nhận khi đã có chuyển hướng đang chạy")
	}
	return nil
}

func (r redirectRow) checkUnicodeForms(ctx context.Context, q db.Querier, in RedirectEdit) error {
	if in.Action == changes.ActionDelete {
		return nil
	}
	if r.live == nil {
		if err := domain.CheckStoredPath("from_path", r.path); err != nil {
			return err
		}
	}
	paths := []string{r.path}
	if in.ToPath != nil {
		to, err := redirectdomain.NormalizeTarget(*in.ToPath)
		if err != nil {
			return err
		}
		paths = append(paths, to)
	}
	other, err := infrastructure.OtherUnicodeForm(ctx, q, paths)
	if err != nil || other == "" {
		return err
	}
	return apperr.NewConflictError("đường dẫn " + other + " đã có ở một dạng Unicode khác (trông giống hệt, khác mã chữ có dấu), xử lý dòng đó trên trang quản trị trước")
}

func (r redirectRow) readAt() (at time.Time) {
	if r.live != nil {
		at = r.live.UpdatedAt()
	}
	if r.draft != nil && r.draft.DraftedAt.After(at) {
		at = r.draft.DraftedAt
	}
	return at
}

func (r redirectRow) write(ctx context.Context, store redirect.ReleaseStore, actor string, in RedirectEdit) (*redirectdomain.Draft, error) {
	edit := redirectdomain.UpdateRedirectInput{ID: in.ID, ToPath: in.ToPath, Note: in.Note, IsActive: in.IsActive}
	switch {
	case in.Action == changes.ActionCreate:
		created := redirectdomain.CreateRedirectInput{FromPath: in.FromPath}
		if in.ToPath != nil {
			created.ToPath = *in.ToPath
		}
		if in.Note != nil {
			created.Note = *in.Note
		}
		return redirectapplication.DraftCreate(ctx, store, actor, created)
	case in.Action == changes.ActionDelete:
		return redirectapplication.DraftDelete(ctx, store, actor, in.ID)
	case r.live == nil:
		return redirectapplication.DraftAmend(ctx, store, actor, r.path, edit)
	}
	return redirectapplication.DraftUpdate(ctx, store, actor, edit)
}

func (r redirectRow) changed(written *redirectdomain.Draft) []string {
	var shown redirectdomain.Draft
	switch {
	case r.draft != nil:
		shown = *r.draft
	case r.live != nil:
		shown = redirectdomain.Draft{FromPath: r.path, Action: redirectdomain.DraftUpsert, ToPath: r.live.ToPath(), IsActive: r.live.IsActive(), Note: r.live.Note()}
	default:
		shown = redirectdomain.Draft{Action: redirectdomain.DraftUpsert, IsActive: true}
	}
	if written.Action == redirectdomain.DraftDelete {
		if shown.Action == redirectdomain.DraftDelete {
			return nil
		}
		return []string{"action"}
	}
	var names []string
	for _, field := range []struct {
		name    string
		changed bool
	}{
		{"action", shown.Action != written.Action},
		{"from_path", shown.FromPath != written.FromPath},
		{"to_path", shown.ToPath != written.ToPath},
		{"is_active", shown.IsActive != written.IsActive},
		{"note", shown.Note != written.Note},
	} {
		if field.changed {
			names = append(names, field.name)
		}
	}
	return names
}

func openExists(message string) error {
	return &apperr.AppError{Status: http.StatusConflict, Code: "OPEN_EXISTS", Message: message}
}
