package presentation

import (
	"context"
	"encoding/json"

	changes "github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/faq/application"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
)

const FAQOrderEntity = "faq_order"

type FAQOrderChanges struct {
	Repo func(db.Querier) FAQStore
}

type faqOrderRequest struct {
	OwnerType string   `json:"owner_type"`
	IDs       []string `json:"ids"`
}

type faqOrderItem struct {
	ID         string `json:"id"`
	Question   string `json:"question"`
	OrderIndex int    `json:"order_index"`
}

type faqOrderSnapshot struct {
	OwnerType string         `json:"owner_type"`
	OwnerID   string         `json:"owner_id"`
	Items     []faqOrderItem `json:"items"`
}

func (c FAQOrderChanges) Snapshot(ctx context.Context, q db.Querier, ownerID string) (*changes.Snapshot, error) {
	faqs, err := c.Repo(q).LockOwner(ctx, ownerID)
	if err != nil || len(faqs) == 0 {
		return nil, err
	}
	items := make([]faqOrderItem, len(faqs))
	for i, faq := range faqs {
		items[i] = faqOrderItem{ID: faq.ID(), Question: faq.Question(), OrderIndex: faq.OrderIndex()}
	}
	return changes.Encode(items[0].Question, faqOrderSnapshot{OwnerType: string(faqs[0].OwnerType()), OwnerID: ownerID, Items: items})
}

func (c FAQOrderChanges) Normalize(_ changes.Action, payload json.RawMessage) (json.RawMessage, error) {
	var req faqOrderRequest
	if err := changes.Decode(payload, &req); err != nil {
		return nil, err
	}
	return json.Marshal(req)
}

func (c FAQOrderChanges) Apply(ctx context.Context, q db.Querier, action changes.Action, ownerID string, payload json.RawMessage) error {
	if action != changes.ActionUpdate {
		return apperr.NewValidationError("thao tác không hỗ trợ: "+string(action), nil)
	}
	var req faqOrderRequest
	if err := changes.Decode(payload, &req); err != nil {
		return err
	}
	repo := c.Repo(q)
	faqs, err := repo.LockOwner(ctx, ownerID)
	if err != nil {
		return err
	}
	if len(faqs) == 0 || string(faqs[0].OwnerType()) != req.OwnerType {
		return apperr.NewNotFoundError("faq")
	}
	return application.ReorderFAQs(ctx, repo, faqs, req.IDs)
}
