package application

import (
	"time"

	"github.com/u-huey/elc-go/internal/faq/domain"
)

type FAQView struct {
	ID          string    `json:"id"`
	OwnerType   string    `json:"owner_type"`
	OwnerID     string    `json:"owner_id"`
	Question    string    `json:"question"`
	Answer      string    `json:"answer"`
	OrderIndex  int       `json:"order_index"`
	IsPublished bool      `json:"is_published"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func NewFAQView(f *domain.FAQ) FAQView {
	return FAQView{
		ID:          f.ID(),
		OwnerType:   string(f.OwnerType()),
		OwnerID:     f.OwnerID(),
		Question:    f.Question(),
		Answer:      f.Answer(),
		OrderIndex:  f.OrderIndex(),
		IsPublished: f.IsPublished(),
		CreatedAt:   f.CreatedAt(),
		UpdatedAt:   f.UpdatedAt(),
	}
}

func NewFAQViews(faqs []*domain.FAQ) []FAQView {
	result := make([]FAQView, len(faqs))
	for i, f := range faqs {
		result[i] = NewFAQView(f)
	}
	return result
}

type CreateFAQRequest struct {
	OwnerType   string `json:"owner_type"`
	OwnerID     string `json:"owner_id"`
	Question    string `json:"question"`
	Answer      string `json:"answer"`
	OrderIndex  int    `json:"order_index"`
	IsPublished bool   `json:"is_published"`
}

type UpdateFAQRequest struct {
	Question    *string `json:"question"`
	Answer      *string `json:"answer"`
	OrderIndex  *int    `json:"order_index"`
	IsPublished *bool   `json:"is_published"`
}

func toCreateFAQInput(req CreateFAQRequest) domain.CreateFAQInput {
	return domain.CreateFAQInput{
		OwnerType:   domain.OwnerType(req.OwnerType),
		OwnerID:     req.OwnerID,
		Question:    req.Question,
		Answer:      req.Answer,
		OrderIndex:  req.OrderIndex,
		IsPublished: req.IsPublished,
	}
}

func toUpdateFAQInput(id string, req UpdateFAQRequest) domain.UpdateFAQInput {
	return domain.UpdateFAQInput{
		ID:          id,
		Question:    req.Question,
		Answer:      req.Answer,
		OrderIndex:  req.OrderIndex,
		IsPublished: req.IsPublished,
	}
}
