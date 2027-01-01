package application

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	changes "github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/mcp/domain"
	"github.com/u-huey/elc-go/internal/mcp/infrastructure"
	"github.com/u-huey/elc-go/internal/platform/apperr"
)

func (p Proposer) checkOwner(ctx context.Context, fields map[string]any) error {
	ownerType, _ := fields["owner_type"].(string)
	ownerID, _ := fields["owner_id"].(string)
	if !slices.Contains(domain.FAQOwnerTypes, ownerType) {
		return invalid("owner_type: phải là một trong: " + strings.Join(domain.FAQOwnerTypes, ", "))
	}
	exists, err := infrastructure.ItemExists(ctx, p.DB, ownerType, ownerID)
	if err == nil && !exists {
		err = apperr.NewNotFoundError("mục " + ownerType + " để gắn câu hỏi")
	}
	return err
}

func (p Proposer) confirmQuestion(ctx context.Context, in Proposal) error {
	current, err := p.Changes.Current(ctx, "faq", in.ID)
	if err != nil {
		return err
	}
	var faq struct {
		Question string `json:"question"`
	}
	if err := json.Unmarshal(current.Data, &faq); err != nil {
		return err
	}
	if strings.TrimSpace(in.ConfirmName) != strings.TrimSpace(faq.Question) {
		return invalid("confirm_name: FAQ xoá là mất hẳn, gõ lại đúng câu hỏi để xác nhận")
	}
	return nil
}

func (p Proposer) newOrder(ctx context.Context, in Proposal) (payload json.RawMessage, expected []string, err error) {
	current, err := p.Changes.Current(ctx, "faq_order", in.ID)
	if err != nil {
		return nil, nil, err
	}
	var order struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	if err := json.Unmarshal(current.Data, &order); err != nil {
		return nil, nil, err
	}
	for _, item := range order.Items {
		expected = append(expected, item.ID)
	}
	switch {
	case !slices.Equal(expected, texts(in.Fields["expected_ids"])):
		return nil, nil, changes.ErrStaleBase
	case slices.Equal(expected, texts(in.Fields["ids"])):
		return nil, nil, errNoChange
	}
	payload, err = json.Marshal(map[string]any{"owner_type": in.Fields["owner_type"], "ids": in.Fields["ids"]})
	return payload, expected, err
}

func texts(value any) []string {
	items, _ := value.([]any)
	out := make([]string, len(items))
	for i, item := range items {
		out[i], _ = item.(string)
	}
	return out
}
