package presentation

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/u-huey/elc-go/internal/attribute/application"
	"github.com/u-huey/elc-go/internal/attribute/domain"
	changesapplication "github.com/u-huey/elc-go/internal/changes/application"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	changespresentation "github.com/u-huey/elc-go/internal/changes/presentation"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/httpserver"
)

type AttributeDefinitionHandler struct {
	repo    domain.AttributeDefinitionRepository
	changes *changesapplication.Service
}

func NewAttributeDefinitionHandler(repo domain.AttributeDefinitionRepository, changes *changesapplication.Service) *AttributeDefinitionHandler {
	return &AttributeDefinitionHandler{repo: repo, changes: changes}
}

func (h *AttributeDefinitionHandler) List(w http.ResponseWriter, r *http.Request) {
	filter := domain.AttributeDefinitionFilter{
		IncludeGlobal:  r.URL.Query().Get("include_global") == "true",
		IncludeDeleted: r.URL.Query().Get("include_deleted") == "true",
	}
	if categoryID := r.URL.Query().Get("category_id"); categoryID != "" {
		filter.CategoryID = &categoryID
	}

	defs, err := application.GetAttributeDefinitions(r.Context(), h.repo, filter)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, toAttributeDefinitionResponseList(defs))
}

func (h *AttributeDefinitionHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	d, err := application.GetAttributeDefinitionByID(r.Context(), h.repo, id)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	if d == nil {
		httpserver.WriteError(w, apperr.NewNotFoundError("attribute_definition"))
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, toAttributeDefinitionResponse(d))
}

func (h *AttributeDefinitionHandler) Create(w http.ResponseWriter, r *http.Request) {
	changespresentation.SubmitBody(w, r, h.changes, AttributeEntity, changes.ActionCreate, "")
}

func (h *AttributeDefinitionHandler) Update(w http.ResponseWriter, r *http.Request) {
	changespresentation.SubmitBody(w, r, h.changes, AttributeEntity, changes.ActionUpdate, chi.URLParam(r, "id"))
}

func (h *AttributeDefinitionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	changespresentation.Submit(w, r, h.changes, AttributeEntity, changes.ActionDelete, chi.URLParam(r, "id"), nil)
}

func (h *AttributeDefinitionHandler) Restore(w http.ResponseWriter, r *http.Request) {
	changespresentation.Submit(w, r, h.changes, AttributeEntity, changes.ActionRestore, chi.URLParam(r, "id"), nil)
}

func (h *AttributeDefinitionHandler) AttachCategories(w http.ResponseWriter, r *http.Request) {
	var req attachCategoriesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpserver.WriteError(w, apperr.NewValidationError("invalid JSON body", nil))
		return
	}
	h.submitCategories(w, r, func(ids []string) []string {
		ids = append(ids, req.CategoryIDs...)
		slices.Sort(ids)
		return slices.Compact(ids)
	})
}

func (h *AttributeDefinitionHandler) DetachCategory(w http.ResponseWriter, r *http.Request) {
	categoryID := chi.URLParam(r, "categoryId")
	h.submitCategories(w, r, func(ids []string) []string {
		return slices.DeleteFunc(ids, func(id string) bool { return id == categoryID })
	})
}

func (h *AttributeDefinitionHandler) submitCategories(w http.ResponseWriter, r *http.Request, edit func([]string) []string) {
	id := chi.URLParam(r, "id")
	payload, err := h.pendingWithCategories(r.Context(), id, edit)
	if err != nil {
		httpserver.WriteError(w, err)
		return
	}
	changespresentation.Submit(w, r, h.changes, AttributeEntity, changes.ActionUpdate, id, payload)
}

func (h *AttributeDefinitionHandler) pendingWithCategories(ctx context.Context, id string, edit func([]string) []string) (map[string]any, error) {
	if uuid.Validate(id) != nil {
		return nil, apperr.NewValidationError("id sai định dạng", nil)
	}
	open, err := h.changes.Open(ctx, AttributeEntity, id)
	if err != nil {
		return nil, err
	}
	payload := map[string]any{}
	var pending updateAttributeDefinitionRequest
	if open != nil {
		if open.Action != changes.ActionUpdate {
			return nil, apperr.NewConflictError("thuộc tính đang có yêu cầu tạo, xoá hoặc khôi phục chờ duyệt")
		}
		if err := errors.Join(changes.Decode(open.Payload, &payload), changes.Decode(open.Payload, &pending)); err != nil {
			return nil, err
		}
	}
	if pending.CategoryIDs == nil {
		current, err := h.repo.GetByID(ctx, id)
		if err != nil {
			return nil, err
		}
		if current == nil {
			return nil, apperr.NewNotFoundError("attribute_definition")
		}
		pending.CategoryIDs = &current.CategoryIDs
	}
	payload["category_ids"] = edit(append([]string{}, *pending.CategoryIDs...))
	return payload, nil
}

func toCreateInput(req createAttributeDefinitionRequest) domain.CreateAttributeDefinitionInput {
	return domain.CreateAttributeDefinitionInput{
		Code: req.Code, Name: req.Name, GroupLabel: req.GroupLabel,
		DataType: req.DataType, Unit: req.Unit, Options: req.Options, OrderIndex: req.OrderIndex, IsRequired: req.IsRequired,
	}
}

func toUpdateInput(id string, req updateAttributeDefinitionRequest) domain.UpdateAttributeDefinitionInput {
	return domain.UpdateAttributeDefinitionInput{
		ID: id, Name: req.Name, GroupLabel: req.GroupLabel, Unit: req.Unit,
		Options: req.Options, OrderIndex: req.OrderIndex, IsRequired: req.IsRequired,
	}
}
