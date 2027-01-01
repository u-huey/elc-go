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

func (p Proposer) checkOwner(ctx context.Context, payload json.RawMessage) error {
	var faq struct {
		OwnerType string `json:"owner_type"`
		OwnerID   string `json:"owner_id"`
	}
	if err := json.Unmarshal(payload, &faq); err != nil {
		return err
	}
	if !slices.Contains(domain.FAQOwnerTypes, faq.OwnerType) {
		return invalid("owner_type: phải là một trong: " + strings.Join(domain.FAQOwnerTypes, ", "))
	}
	exists, err := infrastructure.ItemExists(ctx, p.DB, faq.OwnerType, faq.OwnerID)
	if err == nil && !exists {
		err = apperr.NewNotFoundError("mục " + faq.OwnerType + " để gắn câu hỏi")
	}
	return err
}

func confirmQuestion(in Proposal, current json.RawMessage) error {
	var faq struct {
		Question string `json:"question"`
	}
	if err := json.Unmarshal(current, &faq); err != nil {
		return err
	}
	if strings.TrimSpace(in.ConfirmName) != strings.TrimSpace(faq.Question) {
		return invalid("confirm_name: FAQ xoá là mất hẳn, gõ lại đúng câu hỏi để xác nhận")
	}
	return nil
}

func newOrder(in Proposal, from startingPoint) (payload json.RawMessage, expected []string, err error) {
	var order struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	if err := json.Unmarshal(from.current, &order); err != nil {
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
	if from.open != nil {
		var proposed struct {
			IDs []string `json:"ids"`
		}
		if err := json.Unmarshal(from.open.Payload, &proposed); err != nil {
			return nil, nil, err
		}
		if slices.Equal(proposed.IDs, texts(in.Fields["ids"])) {
			return nil, nil, errNoChange
		}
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
