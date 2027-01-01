package application

import (
	"encoding/json"
	"time"

	"github.com/u-huey/elc-go/internal/branch/domain"
)

type ImageAssetDTO struct {
	URL     string `json:"url"`
	Alt     string `json:"alt,omitempty"`
	Caption string `json:"caption,omitempty"`
}

func toImageAssetDTOList(images []domain.ImageAsset) []ImageAssetDTO {
	result := make([]ImageAssetDTO, len(images))
	for i, img := range images {
		result[i] = ImageAssetDTO{URL: img.URL, Alt: img.Alt, Caption: img.Caption}
	}
	return result
}

func toImageAssetDomainList(dtos []ImageAssetDTO) []domain.ImageAsset {
	if dtos == nil {
		return nil
	}
	result := make([]domain.ImageAsset, len(dtos))
	for i, d := range dtos {
		result[i] = domain.ImageAsset{URL: d.URL, Alt: d.Alt, Caption: d.Caption}
	}
	return result
}

type BranchView struct {
	ID              string          `json:"id"`
	Name            string          `json:"name"`
	NameAlign       string          `json:"name_align"`
	Slug            string          `json:"slug"`
	Address         string          `json:"address"`
	Phone           string          `json:"phone"`
	Email           string          `json:"email"`
	MapsURL         string          `json:"maps_url"`
	MapsEmbed       string          `json:"maps_embed"`
	ProvinceName    *string         `json:"province_name"`
	WardName        *string         `json:"ward_name"`
	PostalCode      *string         `json:"postal_code"`
	Description     json.RawMessage `json:"description"`
	Images          []ImageAssetDTO `json:"images"`
	IsPublished     bool            `json:"is_published"`
	OrderIndex      int             `json:"order_index"`
	MetaTitle       *string         `json:"meta_title"`
	MetaDescription *string         `json:"meta_description"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
	DeletedAt       *time.Time      `json:"deleted_at"`
}

func NewBranchView(b *domain.Branch) BranchView {
	return BranchView{
		ID:              b.ID(),
		Name:            b.Name(),
		NameAlign:       b.NameAlign(),
		Slug:            b.Slug(),
		Address:         b.Address(),
		Phone:           b.Phone(),
		Email:           b.Email(),
		MapsURL:         b.MapsURL(),
		MapsEmbed:       b.MapsEmbed(),
		ProvinceName:    b.ProvinceName(),
		WardName:        b.WardName(),
		PostalCode:      b.PostalCode(),
		Description:     b.Description(),
		Images:          toImageAssetDTOList(b.Images()),
		IsPublished:     b.IsPublished(),
		OrderIndex:      b.OrderIndex(),
		MetaTitle:       b.MetaTitle(),
		MetaDescription: b.MetaDescription(),
		CreatedAt:       b.CreatedAt(),
		UpdatedAt:       b.UpdatedAt(),
		DeletedAt:       b.DeletedAt(),
	}
}

func NewBranchViews(branches []*domain.Branch) []BranchView {
	result := make([]BranchView, len(branches))
	for i, b := range branches {
		result[i] = NewBranchView(b)
	}
	return result
}

type CreateBranchRequest struct {
	Name            string          `json:"name"`
	NameAlign       string          `json:"name_align"`
	Slug            string          `json:"slug"`
	Address         string          `json:"address"`
	Phone           string          `json:"phone"`
	Email           string          `json:"email"`
	MapsURL         string          `json:"maps_url"`
	MapsEmbed       string          `json:"maps_embed"`
	ProvinceName    *string         `json:"province_name"`
	WardName        *string         `json:"ward_name"`
	PostalCode      *string         `json:"postal_code"`
	Description     json.RawMessage `json:"description"`
	Images          []ImageAssetDTO `json:"images"`
	IsPublished     bool            `json:"is_published"`
	OrderIndex      int             `json:"order_index"`
	MetaTitle       *string         `json:"meta_title"`
	MetaDescription *string         `json:"meta_description"`
}

type UpdateBranchRequest struct {
	Name            *string         `json:"name"`
	NameAlign       *string         `json:"name_align"`
	Slug            *string         `json:"slug"`
	Address         *string         `json:"address"`
	Phone           *string         `json:"phone"`
	Email           *string         `json:"email"`
	MapsURL         *string         `json:"maps_url"`
	MapsEmbed       *string         `json:"maps_embed"`
	ProvinceName    *string         `json:"province_name"`
	WardName        *string         `json:"ward_name"`
	PostalCode      *string         `json:"postal_code"`
	Description     json.RawMessage `json:"description"`
	Images          []ImageAssetDTO `json:"images"`
	IsPublished     *bool           `json:"is_published"`
	OrderIndex      *int            `json:"order_index"`
	MetaTitle       *string         `json:"meta_title"`
	MetaDescription *string         `json:"meta_description"`
}

func toCreateBranchInput(req CreateBranchRequest) domain.CreateBranchInput {
	return domain.CreateBranchInput{
		Name:            req.Name,
		NameAlign:       req.NameAlign,
		Slug:            req.Slug,
		Address:         req.Address,
		Phone:           req.Phone,
		Email:           req.Email,
		MapsURL:         req.MapsURL,
		MapsEmbed:       req.MapsEmbed,
		ProvinceName:    req.ProvinceName,
		WardName:        req.WardName,
		PostalCode:      req.PostalCode,
		Description:     req.Description,
		Images:          toImageAssetDomainList(req.Images),
		IsPublished:     req.IsPublished,
		OrderIndex:      req.OrderIndex,
		MetaTitle:       req.MetaTitle,
		MetaDescription: req.MetaDescription,
	}
}

func toUpdateBranchInput(id string, req UpdateBranchRequest) domain.UpdateBranchInput {
	return domain.UpdateBranchInput{
		ID:              id,
		Name:            req.Name,
		NameAlign:       req.NameAlign,
		Slug:            req.Slug,
		Address:         req.Address,
		Phone:           req.Phone,
		Email:           req.Email,
		MapsURL:         req.MapsURL,
		MapsEmbed:       req.MapsEmbed,
		ProvinceName:    req.ProvinceName,
		WardName:        req.WardName,
		PostalCode:      req.PostalCode,
		Description:     req.Description,
		Images:          toImageAssetDomainList(req.Images),
		IsPublished:     req.IsPublished,
		OrderIndex:      req.OrderIndex,
		MetaTitle:       req.MetaTitle,
		MetaDescription: req.MetaDescription,
	}
}
