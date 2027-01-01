package application

import (
	"encoding/json"
	"time"

	"github.com/u-huey/elc-go/internal/service/domain"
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

type BriefFieldDTO struct {
	Key     string   `json:"key"`
	Label   string   `json:"label"`
	Kind    string   `json:"kind"`
	Unit    string   `json:"unit,omitempty"`
	Options []string `json:"options,omitempty"`
}

func toBriefFieldDTOList(fields []domain.BriefField) []BriefFieldDTO {
	result := make([]BriefFieldDTO, len(fields))
	for i, f := range fields {
		result[i] = BriefFieldDTO{Key: f.Key, Label: f.Label, Kind: f.Kind, Unit: f.Unit, Options: f.Options}
	}
	return result
}

func toBriefFieldDomainList(dtos []BriefFieldDTO) []domain.BriefField {
	if dtos == nil {
		return nil
	}
	result := make([]domain.BriefField, len(dtos))
	for i, d := range dtos {
		result[i] = domain.BriefField{Key: d.Key, Label: d.Label, Kind: d.Kind, Unit: d.Unit, Options: d.Options}
	}
	return result
}

type ServiceView struct {
	TopicLabels     []string        `json:"topic_labels,omitempty"`
	ID              string          `json:"id"`
	Title           string          `json:"title"`
	ShortTitle      *string         `json:"short_title,omitempty"`
	TitleAlign      string          `json:"title_align"`
	Slug            string          `json:"slug"`
	Labels          []string        `json:"labels"`
	Line            string          `json:"line"`
	BriefPrompts    []string        `json:"brief_prompts"`
	BriefFields     []BriefFieldDTO `json:"brief_fields"`
	CategoryIDs     []string        `json:"category_ids"`
	Description     *string         `json:"description"`
	Content         json.RawMessage `json:"content"`
	Images          []ImageAssetDTO `json:"images"`
	MetaTitle       *string         `json:"meta_title"`
	MetaDescription *string         `json:"meta_description"`
	IsPublished     bool            `json:"is_published"`
	OrderIndex      int             `json:"order_index"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
	DeletedAt       *time.Time      `json:"deleted_at"`
}

func NewServiceView(sr *domain.ServiceWithRelations) ServiceView {
	resp := ServiceView{
		ID:              sr.ID(),
		TopicLabels:     sr.TopicLabels(),
		Title:           sr.Title(),
		ShortTitle:      sr.ShortTitle(),
		TitleAlign:      sr.TitleAlign(),
		Slug:            sr.Slug(),
		Labels:          sr.Labels(),
		Line:            sr.Line(),
		BriefPrompts:    orEmpty(sr.BriefPrompts()),
		BriefFields:     toBriefFieldDTOList(sr.BriefFields()),
		CategoryIDs:     orEmpty(sr.CategoryIDs),
		Description:     sr.Description(),
		Content:         sr.Content(),
		Images:          toImageAssetDTOList(sr.Images()),
		MetaTitle:       sr.MetaTitle(),
		MetaDescription: sr.MetaDescription(),
		IsPublished:     sr.IsPublished(),
		OrderIndex:      sr.OrderIndex(),
		CreatedAt:       sr.CreatedAt(),
		UpdatedAt:       sr.UpdatedAt(),
		DeletedAt:       sr.DeletedAt(),
	}
	return resp
}

func NewServiceViews(services []*domain.ServiceWithRelations) []ServiceView {
	result := make([]ServiceView, len(services))
	for i, s := range services {
		result[i] = NewServiceView(s)
	}
	return result
}

type CreateServiceRequest struct {
	TopicLabels     []string        `json:"topic_labels"`
	Title           string          `json:"title"`
	ShortTitle      *string         `json:"short_title"`
	TitleAlign      string          `json:"title_align"`
	Slug            string          `json:"slug"`
	Labels          []string        `json:"labels"`
	Line            string          `json:"line"`
	BriefPrompts    []string        `json:"brief_prompts"`
	BriefFields     []BriefFieldDTO `json:"brief_fields"`
	CategoryIDs     []string        `json:"category_ids"`
	Description     *string         `json:"description"`
	Content         json.RawMessage `json:"content"`
	Images          []ImageAssetDTO `json:"images"`
	MetaTitle       *string         `json:"meta_title"`
	MetaDescription *string         `json:"meta_description"`
	IsPublished     bool            `json:"is_published"`
	OrderIndex      int             `json:"order_index"`
}

type UpdateServiceRequest struct {
	TopicLabels     []string        `json:"topic_labels"`
	Title           *string         `json:"title"`
	ShortTitle      *string         `json:"short_title"`
	TitleAlign      *string         `json:"title_align"`
	Slug            *string         `json:"slug"`
	Labels          []string        `json:"labels"`
	Line            *string         `json:"line"`
	BriefPrompts    []string        `json:"brief_prompts"`
	BriefFields     []BriefFieldDTO `json:"brief_fields"`
	CategoryIDs     []string        `json:"category_ids"`
	Description     *string         `json:"description"`
	Content         json.RawMessage `json:"content"`
	Images          []ImageAssetDTO `json:"images"`
	MetaTitle       *string         `json:"meta_title"`
	MetaDescription *string         `json:"meta_description"`
	IsPublished     *bool           `json:"is_published"`
	OrderIndex      *int            `json:"order_index"`
}

func orEmpty(list []string) []string {
	if list == nil {
		return []string{}
	}
	return list
}

func toCreateServiceInput(req CreateServiceRequest) domain.CreateServiceInput {
	return domain.CreateServiceInput{
		TopicLabels:     req.TopicLabels,
		Title:           req.Title,
		ShortTitle:      req.ShortTitle,
		TitleAlign:      req.TitleAlign,
		Slug:            req.Slug,
		Labels:          req.Labels,
		Line:            req.Line,
		BriefPrompts:    req.BriefPrompts,
		BriefFields:     toBriefFieldDomainList(req.BriefFields),
		CategoryIDs:     req.CategoryIDs,
		Description:     req.Description,
		Content:         req.Content,
		Images:          toImageAssetDomainList(req.Images),
		MetaTitle:       req.MetaTitle,
		MetaDescription: req.MetaDescription,
		IsPublished:     req.IsPublished,
		OrderIndex:      req.OrderIndex,
	}
}

func toUpdateServiceInput(id string, req UpdateServiceRequest) domain.UpdateServiceInput {
	return domain.UpdateServiceInput{
		ID:              id,
		TopicLabels:     req.TopicLabels,
		Title:           req.Title,
		ShortTitle:      req.ShortTitle,
		TitleAlign:      req.TitleAlign,
		Slug:            req.Slug,
		Labels:          req.Labels,
		Line:            req.Line,
		BriefPrompts:    req.BriefPrompts,
		BriefFields:     toBriefFieldDomainList(req.BriefFields),
		CategoryIDs:     req.CategoryIDs,
		Description:     req.Description,
		Content:         req.Content,
		Images:          toImageAssetDomainList(req.Images),
		MetaTitle:       req.MetaTitle,
		MetaDescription: req.MetaDescription,
		IsPublished:     req.IsPublished,
		OrderIndex:      req.OrderIndex,
	}
}
