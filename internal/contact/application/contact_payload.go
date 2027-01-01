package application

import "github.com/u-huey/elc-go/internal/contact/domain"

type ContactView struct {
	ID         string  `json:"id"`
	Type       string  `json:"type"`
	Label      *string `json:"label"`
	Value      string  `json:"value"`
	IsActive   bool    `json:"is_active"`
	OrderIndex int     `json:"order_index"`
	Href       string  `json:"href"`
	IsExternal bool    `json:"is_external"`
}

func NewContactView(c *domain.Contact) ContactView {
	return ContactView{
		ID:         c.ID(),
		Type:       c.Type(),
		Label:      c.Label(),
		Value:      c.Value(),
		IsActive:   c.IsActive(),
		OrderIndex: c.OrderIndex(),
		Href:       c.Href(),
		IsExternal: c.IsExternal(),
	}
}

func NewContactViews(contacts []*domain.Contact) []ContactView {
	result := make([]ContactView, len(contacts))
	for i, c := range contacts {
		result[i] = NewContactView(c)
	}
	return result
}

type CreateContactRequest struct {
	Type       string  `json:"type"`
	Label      *string `json:"label"`
	Value      string  `json:"value"`
	IsActive   bool    `json:"is_active"`
	OrderIndex int     `json:"order_index"`
}

type UpdateContactRequest struct {
	Type       *string `json:"type"`
	Label      *string `json:"label"`
	Value      *string `json:"value"`
	IsActive   *bool   `json:"is_active"`
	OrderIndex *int    `json:"order_index"`
}

func toCreateContactInput(req CreateContactRequest) domain.CreateContactInput {
	return domain.CreateContactInput{
		Type:       req.Type,
		Label:      req.Label,
		Value:      req.Value,
		IsActive:   req.IsActive,
		OrderIndex: req.OrderIndex,
	}
}

func toUpdateContactInput(id string, req UpdateContactRequest) domain.UpdateContactInput {
	return domain.UpdateContactInput{
		ID:         id,
		Type:       req.Type,
		Label:      req.Label,
		Value:      req.Value,
		IsActive:   req.IsActive,
		OrderIndex: req.OrderIndex,
	}
}
