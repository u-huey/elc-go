package application

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
)

func (s *Service) Approve(ctx context.Context, id, actor string, version int) (*domain.Change, error) {
	if err := s.requireApprover(ctx, actor); err != nil {
		return nil, err
	}
	ctx = domain.WithActor(ctx, actor)
	return s.change(ctx, id, func(q db.Querier, c *domain.Change) (domain.Event, error) {
		event := domain.Event{Name: "applied", Actor: actor}
		if err := c.Decide(actor, version, domain.StatusApplied); err != nil {
			return event, err
		}
		m, err := s.module(c.EntityType)
		if err != nil {
			return event, err
		}
		if r, ok := m.(domain.Reviver); ok && c.Action == domain.ActionCreate {
			revived, err := r.Revives(ctx, q, c.Payload)
			if err != nil {
				return event, err
			}
			if revived != "" && revived != c.EntityID {
				return event, domain.ErrBaseChanged
			}
		}
		current, err := m.Snapshot(ctx, q, c.EntityID)
		if err != nil {
			return event, err
		}
		var data json.RawMessage
		if current != nil {
			data = current.Data
		}
		if !sameJSON(data, c.Before) {
			return event, domain.ErrBaseChanged
		}
		if err := m.Apply(ctx, q, c.Action, c.EntityID, c.Payload); err != nil {
			return event, applyFailed(err)
		}
		return event, nil
	})
}

func (s *Service) Reject(ctx context.Context, id, actor string, version int, reason string) (*domain.Change, error) {
	if err := s.requireApprover(ctx, actor); err != nil {
		return nil, err
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return nil, apperr.NewValidationError("cần lý do trả về", nil)
	}
	return s.change(ctx, id, func(_ db.Querier, c *domain.Change) (domain.Event, error) {
		err := c.Decide(actor, version, domain.StatusRejected)
		c.Reason = reason
		return domain.Event{Name: "rejected", Actor: actor, Reason: reason}, err
	})
}

func (s *Service) Withdraw(ctx context.Context, id, actor string, version int, via domain.Via) (*domain.Change, error) {
	return s.change(ctx, id, func(_ db.Querier, c *domain.Change) (domain.Event, error) {
		if err := c.CheckRequester(actor, via); err != nil {
			return domain.Event{}, err
		}
		return domain.Event{Name: "withdrawn", Actor: actor, Via: via}, c.Withdraw(actor, version)
	})
}

func (s *Service) change(ctx context.Context, id string, mutate func(db.Querier, *domain.Change) (domain.Event, error)) (*domain.Change, error) {
	var c *domain.Change
	err := s.store.InTx(ctx, func(repo domain.Repository, q db.Querier) error {
		var err error
		if c, err = s.find(ctx, repo, id, true); err != nil {
			return err
		}
		event, err := mutate(q, c)
		if err != nil {
			return err
		}
		return save(ctx, repo, c, event)
	})
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) find(ctx context.Context, repo domain.Repository, id string, lock bool) (*domain.Change, error) {
	c, err := repo.Get(ctx, id, lock)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return nil, apperr.NewNotFoundError("yêu cầu")
	}
	return c, nil
}

func (s *Service) requireApprover(ctx context.Context, actor string) error {
	ok, err := s.approvers.CanApprove(ctx, actor)
	if err != nil {
		return apperr.NewInternalError(err)
	}
	if !ok {
		return domain.ErrNotApprover
	}
	return nil
}

func applyError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && strings.HasPrefix(pgErr.Code, "23") {
		return apperr.NewConflictError(constraintMessage(pgErr))
	}
	return err
}

func constraintMessage(err *pgconn.PgError) string {
	switch {
	case err.TableName == "" && err.ConstraintName == "":
		return err.Message
	case err.Code == "23503":
		return "nội dung liên quan không còn tồn tại"
	case err.Code != "23505":
		return "dữ liệu thiếu hoặc không hợp lệ"
	}
	key := strings.TrimPrefix(err.ConstraintName, err.TableName+"_")
	switch {
	case strings.Contains(key, "slug"):
		return "đường dẫn (slug) đã được dùng"
	case strings.Contains(key, "name"):
		return "tên đã được dùng"
	case strings.Contains(key, "code"), strings.Contains(key, "sku"), strings.Contains(key, "mpn"):
		return "mã đã được dùng"
	}
	return "dữ liệu bị trùng với nội dung đã có"
}

func applyFailed(err error) error {
	var appErr *apperr.AppError
	if !errors.As(applyError(err), &appErr) || appErr.Status >= http.StatusInternalServerError {
		return err
	}
	return &apperr.AppError{Status: http.StatusConflict, Code: "APPLY_FAILED", Message: appErr.Message, Fields: appErr.Fields, Err: err}
}

func sameJSON(a, b json.RawMessage) bool {
	var x, y any
	if len(a) > 0 && json.Unmarshal(a, &x) != nil {
		return false
	}
	if len(b) > 0 && json.Unmarshal(b, &y) != nil {
		return false
	}
	return reflect.DeepEqual(x, y)
}
