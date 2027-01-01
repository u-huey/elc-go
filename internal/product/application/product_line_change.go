package application

import (
	"context"
	"encoding/json"
	"time"

	changes "github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
	"github.com/u-huey/elc-go/internal/product/domain"
)

const (
	ProductEntity     = "product"
	ProductLineEntity = "product_line"
)

type ProductLineCreate struct {
	BrandID     string   `json:"brand_id"`
	CategoryID  *string  `json:"category_id,omitempty"`
	Code        string   `json:"code"`
	Name        string   `json:"name"`
	TierRank    int      `json:"tier_rank"`
	Description *string  `json:"description,omitempty"`
	MpnPrefixes []string `json:"mpn_prefixes,omitempty"`
}

type ProductLineUpdate struct {
	CategoryID  *string  `json:"category_id"`
	Name        string   `json:"name"`
	TierRank    int      `json:"tier_rank"`
	Description *string  `json:"description"`
	MpnPrefixes []string `json:"mpn_prefixes"`
}

type productLineSnapshot struct {
	BrandID     string     `json:"brand_id"`
	CategoryID  *string    `json:"category_id"`
	Code        string     `json:"code"`
	Name        string     `json:"name"`
	TierRank    int        `json:"tier_rank"`
	Description *string    `json:"description"`
	MpnPrefixes []string   `json:"mpn_prefixes"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at"`
}

type ProductLineChanges struct {
	Repo func(db.Querier) domain.ProductLineRepository
}

func (p ProductLineChanges) Snapshot(ctx context.Context, q db.Querier, id string) (*changes.Snapshot, error) {
	l, err := p.Repo(q).Lock(ctx, id)
	if err != nil || l == nil {
		return nil, err
	}
	data, err := json.Marshal(productLineSnapshot{
		BrandID: l.BrandID(), CategoryID: l.CategoryID(), Code: l.Code(), Name: l.Name(), TierRank: l.TierRank(),
		Description: l.Description(), MpnPrefixes: l.MpnPrefixes(), UpdatedAt: l.UpdatedAt(), DeletedAt: l.DeletedAt(),
	})
	if err != nil {
		return nil, err
	}
	return &changes.Snapshot{Title: l.Name(), Data: data}, nil
}

func (p ProductLineChanges) Merge(action changes.Action, base, patch json.RawMessage) (json.RawMessage, error) {
	var whole any = &ProductLineUpdate{}
	if action == changes.ActionCreate {
		whole = &ProductLineCreate{}
	}
	for _, layer := range []json.RawMessage{base, patch} {
		if err := decodePayload(layer, whole); err != nil {
			return nil, err
		}
	}
	return json.Marshal(whole)
}

func (p ProductLineChanges) Apply(ctx context.Context, q db.Querier, action changes.Action, id string, payload json.RawMessage) error {
	repo := p.Repo(q)
	if action == changes.ActionCreate {
		var in ProductLineCreate
		if err := decodePayload(payload, &in); err != nil {
			return err
		}
		_, err := CreateProductLine(ctx, repo, domain.CreateProductLineInput{
			ID: id, BrandID: in.BrandID, CategoryID: in.CategoryID, Code: in.Code, Name: in.Name,
			TierRank: in.TierRank, Description: in.Description, MpnPrefixes: in.MpnPrefixes,
		})
		return err
	}

	line, err := repo.Lock(ctx, id)
	if err != nil {
		return err
	}
	if line == nil || line.IsDeleted() != (action == changes.ActionRestore) {
		return apperr.NewNotFoundError("product line")
	}
	switch action {
	case changes.ActionUpdate:
		var in ProductLineUpdate
		if err := decodePayload(payload, &in); err != nil {
			return err
		}
		_, err := UpdateProductLine(ctx, repo, domain.UpdateProductLineInput{
			ID: id, CategoryID: in.CategoryID, Name: in.Name, TierRank: in.TierRank,
			Description: in.Description, MpnPrefixes: in.MpnPrefixes,
		})
		return err
	case changes.ActionDelete:
		return DeleteProductLine(ctx, repo, id)
	default:
		return RestoreProductLine(ctx, repo, id)
	}
}

func decodePayload(payload json.RawMessage, into any) error {
	if err := json.Unmarshal(payload, into); err != nil {
		return apperr.NewValidationError("dữ liệu yêu cầu sai định dạng", nil)
	}
	return nil
}
