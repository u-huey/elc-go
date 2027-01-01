package presentation

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	authdomain "github.com/u-huey/elc-go/internal/auth/domain"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/u-huey/elc-go/internal/branch/application"
	"github.com/u-huey/elc-go/internal/branch/domain"
	changesapplication "github.com/u-huey/elc-go/internal/changes/application"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	changespresentation "github.com/u-huey/elc-go/internal/changes/presentation"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/httpserver"
)

type BranchHandler struct {
	repo    domain.BranchRepository
	changes *changesapplication.Service
}

func NewBranchHandler(repo domain.BranchRepository, changes *changesapplication.Service) *BranchHandler {
	return &BranchHandler{repo: repo, changes: changes}
}

func (h *BranchHandler) List(w http.ResponseWriter, r *http.Request) {
	var isPublished *bool
	if raw := r.URL.Query().Get("is_published"); raw != "" {
		val := raw == "true"
		isPublished = &val
	}

	filter := domain.BranchFilter{
		IsPublished: isPublished,
		Search:      r.URL.Query().Get("search"),
	}

	if raw := r.URL.Query().Get("limit"); raw != "" {
		limit, err := strconv.Atoi(raw)
		if err != nil {
			httpserver.WriteError(w, apperr.NewValidationError("invalid limit query param", nil))
			return
		}
		filter.Limit = limit
	}
	if raw := r.URL.Query().Get("offset"); raw != "" {
		offset, err := strconv.Atoi(raw)
		if err != nil {
			httpserver.WriteError(w, apperr.NewValidationError("invalid offset query param", nil))
			return
		}
		filter.Offset = offset
	}

	branches, err := application.GetBranches(r.Context(), h.repo, filter)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, application.NewBranchViews(branches))
}

func (h *BranchHandler) Count(w http.ResponseWriter, r *http.Request) {
	var isPublished *bool
	if raw := r.URL.Query().Get("is_published"); raw != "" {
		val := raw == "true"
		isPublished = &val
	}

	filter := domain.BranchFilter{
		IsPublished: isPublished,
		Search:      r.URL.Query().Get("search"),
	}

	count, err := application.CountBranches(r.Context(), h.repo, filter)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, map[string]int{"count": count})
}

func (h *BranchHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	b, err := application.GetBranchByID(r.Context(), h.repo, id)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	if b == nil || (!b.IsPublished() && !httpserver.HasRole(r, authdomain.CanWriteContent)) {
		httpserver.WriteError(w, apperr.NewNotFoundError("branch"))
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, application.NewBranchView(b))
}

func (h *BranchHandler) GetBySlug(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")

	b, err := application.GetBranchBySlug(r.Context(), h.repo, slug)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	if b == nil || (!b.IsPublished() && !httpserver.HasRole(r, authdomain.CanWriteContent)) {
		httpserver.WriteError(w, apperr.NewNotFoundError("branch"))
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, application.NewBranchView(b))
}

func (h *BranchHandler) Create(w http.ResponseWriter, r *http.Request) {
	changespresentation.SubmitBody(w, r, h.changes, BranchEntity, changes.ActionCreate, "")
}

func (h *BranchHandler) Update(w http.ResponseWriter, r *http.Request) {
	changespresentation.SubmitBody(w, r, h.changes, BranchEntity, changes.ActionUpdate, chi.URLParam(r, "id"))
}

func (h *BranchHandler) Delete(w http.ResponseWriter, r *http.Request) {
	changespresentation.Submit(w, r, h.changes, BranchEntity, changes.ActionDelete, chi.URLParam(r, "id"), nil)
}

func (h *BranchHandler) UpdateOrder(w http.ResponseWriter, r *http.Request) {
	var req struct {
		OrderIndex int `json:"order_index"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpserver.WriteError(w, apperr.NewValidationError("invalid JSON body", nil))
		return
	}

	id := chi.URLParam(r, "id")
	payload, err := h.pendingUpdate(r.Context(), id)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	payload["order_index"] = req.OrderIndex
	changespresentation.Submit(w, r, h.changes, BranchEntity, changes.ActionUpdate, id, payload)
}

func (h *BranchHandler) pendingUpdate(ctx context.Context, id string) (map[string]any, error) {
	payload := map[string]any{}
	if uuid.Validate(id) != nil {
		return nil, apperr.NewValidationError("id sai định dạng", nil)
	}
	open, err := h.changes.Open(ctx, BranchEntity, id)
	if err != nil || open == nil {
		return payload, err
	}
	if open.Action != changes.ActionUpdate {
		return nil, apperr.NewConflictError("chi nhánh đang có yêu cầu tạo hoặc xoá chờ duyệt")
	}
	return payload, changes.Decode(open.Payload, &payload)
}
