package application

import (
	"encoding/json"
	"time"

	"github.com/u-huey/elc-go/internal/project/domain"
)

type ImageAssetDTO struct {
	URL     string `json:"url"`
	Alt     string `json:"alt,omitempty"`
	Caption string `json:"caption,omitempty"`
	Role    string `json:"role,omitempty"`
}

func toImageAssetDTOList(images []domain.ImageAsset) []ImageAssetDTO {
	result := make([]ImageAssetDTO, len(images))
	for i, img := range images {
		result[i] = ImageAssetDTO{URL: img.URL, Alt: img.Alt, Caption: img.Caption, Role: img.Role}
	}
	return result
}

func toImageAssetDomainList(dtos []ImageAssetDTO) []domain.ImageAsset {
	if dtos == nil {
		return nil
	}
	result := make([]domain.ImageAsset, len(dtos))
	for i, d := range dtos {
		result[i] = domain.ImageAsset{URL: d.URL, Alt: d.Alt, Caption: d.Caption, Role: d.Role}
	}
	return result
}

type ProjectTypeRefView struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type CategoryGroupRefView struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type ProjectCategoryView struct {
	ID        string                `json:"id"`
	Name      string                `json:"name"`
	Slug      string                `json:"slug"`
	GroupID   *string               `json:"group_id"`
	Condition string                `json:"condition"`
	Group     *CategoryGroupRefView `json:"group"`
}

type ProjectServiceView struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Slug  string `json:"slug"`
	Line  string `json:"line"`
}

type FactsDTO struct {
	Province           string     `json:"province"`
	Ward               string     `json:"ward"`
	CompletedPrecision string     `json:"completed_precision"`
	ClientKind         *string    `json:"client_kind"`
	ClientConsentAt    *time.Time `json:"client_consent_at"`
	ClientConsentNote  string     `json:"client_consent_note"`
	IndoorUnits        *int       `json:"indoor_units"`
	CapacityHP         *float64   `json:"capacity_hp"`
	AirflowM3H         *int       `json:"airflow_m3h"`
	AreaM2             *float64   `json:"area_m2"`
	Floors             *int       `json:"floors"`
	DurationDays       *int       `json:"duration_days"`
	WarrantyMonths     *int       `json:"warranty_months"`
	Brands             []string   `json:"brands"`
}

func toFactsDTO(f domain.ProjectFacts) FactsDTO {
	brands := f.Brands
	if brands == nil {
		brands = []string{}
	}
	return FactsDTO{
		Province: f.Province, Ward: f.Ward, CompletedPrecision: f.CompletedPrecision,
		ClientKind: f.ClientKind, ClientConsentAt: f.ClientConsentAt, ClientConsentNote: f.ClientConsentNote,
		IndoorUnits: f.IndoorUnits, CapacityHP: f.CapacityHP, AirflowM3H: f.AirflowM3H, AreaM2: f.AreaM2,
		Floors: f.Floors, DurationDays: f.DurationDays, WarrantyMonths: f.WarrantyMonths, Brands: brands,
	}
}

func (d FactsDTO) toDomain() domain.ProjectFacts {
	return domain.ProjectFacts{
		Province: d.Province, Ward: d.Ward, CompletedPrecision: d.CompletedPrecision,
		ClientKind: d.ClientKind, ClientConsentAt: d.ClientConsentAt, ClientConsentNote: d.ClientConsentNote,
		IndoorUnits: d.IndoorUnits, CapacityHP: d.CapacityHP, AirflowM3H: d.AirflowM3H, AreaM2: d.AreaM2,
		Floors: d.Floors, DurationDays: d.DurationDays, WarrantyMonths: d.WarrantyMonths, Brands: d.Brands,
	}
}

type ProjectView struct {
	TopicLabels       []string              `json:"topic_labels,omitempty"`
	ID                string                `json:"id"`
	Title             string                `json:"title"`
	ShortTitle        *string               `json:"short_title,omitempty"`
	TitleAlign        string                `json:"title_align"`
	Slug              string                `json:"slug"`
	Description       json.RawMessage       `json:"description"`
	Images            []ImageAssetDTO       `json:"images"`
	IsFeatured        bool                  `json:"is_featured"`
	IsPublished       bool                  `json:"is_published"`
	MetaTitle         *string               `json:"meta_title"`
	MetaDescription   *string               `json:"meta_description"`
	OrderIndex        int                   `json:"order_index"`
	ProjectTypeID     *string               `json:"project_type_id"`
	ClientName        string                `json:"client_name"`
	Location          string                `json:"location"`
	CompletedAt       *time.Time            `json:"completed_at"`
	TestimonialQuote  string                `json:"testimonial_quote"`
	TestimonialAuthor string                `json:"testimonial_author"`
	Facts             FactsDTO              `json:"facts"`
	PublishGaps       []string              `json:"publish_gaps,omitempty"`
	CreatedAt         time.Time             `json:"created_at"`
	UpdatedAt         time.Time             `json:"updated_at"`
	DeletedAt         *time.Time            `json:"deleted_at"`
	ProjectType       *ProjectTypeRefView   `json:"project_type"`
	Categories        []ProjectCategoryView `json:"categories"`
	Services          []ProjectServiceView  `json:"services"`
}

func NewPublicProjectView(p *domain.ProjectWithRelations) ProjectView {
	return renderProject(p, false, false)
}

func NewStaffProjectView(p *domain.ProjectWithRelations) ProjectView {
	return renderProject(p, true, true)
}

func renderProject(p *domain.ProjectWithRelations, admin, withGaps bool) ProjectView {
	var projectType *ProjectTypeRefView
	if p.ProjectType != nil && (admin || !p.ProjectType.Hidden) {
		projectType = &ProjectTypeRefView{ID: p.ProjectType.ID, Name: p.ProjectType.Name, Slug: p.ProjectType.Slug}
	}

	categories := make([]ProjectCategoryView, 0, len(p.Categories))
	for _, c := range p.Categories {
		if !admin && c.Hidden {
			continue
		}
		var group *CategoryGroupRefView
		if c.Group != nil && (admin || !c.Group.Hidden) {
			group = &CategoryGroupRefView{ID: c.Group.ID, Name: c.Group.Name}
		}
		categories = append(categories, ProjectCategoryView{
			ID: c.ID, Name: c.Name, Slug: c.Slug, GroupID: c.GroupID, Condition: c.Condition,
			Group: group,
		})
	}

	services := make([]ProjectServiceView, 0, len(p.Services))
	for _, s := range p.Services {
		if admin || !s.Hidden {
			services = append(services, ProjectServiceView{ID: s.ID, Title: s.Title, Slug: s.Slug, Line: s.Line})
		}
	}

	facts := toFactsDTO(p.Facts())
	clientName := p.ClientName()
	var gaps []string
	if admin {
		if withGaps {
			gaps = domain.PublishGaps(p.Project, len(p.Services), len(p.Categories))
		}
	} else {
		if !p.ClientNamePublic() {
			clientName = ""
		}
		facts.ClientConsentAt = nil
		facts.ClientConsentNote = ""
	}

	return ProjectView{
		ID:                p.ID(),
		TopicLabels:       p.TopicLabels(),
		Title:             p.Title(),
		ShortTitle:        p.ShortTitle(),
		TitleAlign:        p.TitleAlign(),
		Slug:              p.Slug(),
		Description:       p.Description(),
		Images:            toImageAssetDTOList(p.Images()),
		IsFeatured:        p.IsFeatured(),
		IsPublished:       p.IsPublished(),
		MetaTitle:         p.MetaTitle(),
		MetaDescription:   p.MetaDescription(),
		OrderIndex:        p.OrderIndex(),
		ProjectTypeID:     p.ProjectTypeID(),
		ClientName:        clientName,
		Location:          p.Location(),
		CompletedAt:       p.CompletedAt(),
		TestimonialQuote:  p.TestimonialQuote(),
		TestimonialAuthor: p.TestimonialAuthor(),
		Facts:             facts,
		PublishGaps:       gaps,
		CreatedAt:         p.CreatedAt(),
		UpdatedAt:         p.UpdatedAt(),
		DeletedAt:         p.DeletedAt(),
		ProjectType:       projectType,
		Categories:        categories,
		Services:          services,
	}
}

func NewProjectViews(projects []*domain.ProjectWithRelations, admin bool) []ProjectView {
	result := make([]ProjectView, len(projects))
	for i, p := range projects {
		if admin {
			result[i] = NewStaffProjectView(p)
		} else {
			result[i] = NewPublicProjectView(p)
		}
	}
	return result
}

func newPlainProjectView(p *domain.Project) ProjectView {
	return renderProject(&domain.ProjectWithRelations{Project: p}, true, false)
}

type CategoryConditionDTO struct {
	CategoryID string `json:"category_id"`
	Condition  string `json:"condition"`
}

func toCategoryConditionDomainList(dtos []CategoryConditionDTO) []domain.CategoryCondition {
	if dtos == nil {
		return nil
	}
	result := make([]domain.CategoryCondition, len(dtos))
	for i, d := range dtos {
		result[i] = domain.CategoryCondition{CategoryID: d.CategoryID, Condition: d.Condition}
	}
	return result
}

func toCategoryConditionDomainPtr(dtos *[]CategoryConditionDTO) *[]domain.CategoryCondition {
	if dtos == nil {
		return nil
	}
	converted := toCategoryConditionDomainList(*dtos)
	if converted == nil {
		converted = []domain.CategoryCondition{}
	}
	return &converted
}

type CreateProjectRequest struct {
	TopicLabels       []string               `json:"topic_labels"`
	Title             string                 `json:"title"`
	ShortTitle        *string                `json:"short_title"`
	TitleAlign        string                 `json:"title_align"`
	Slug              string                 `json:"slug"`
	Description       json.RawMessage        `json:"description"`
	Images            []ImageAssetDTO        `json:"images"`
	IsFeatured        bool                   `json:"is_featured"`
	IsPublished       bool                   `json:"is_published"`
	MetaTitle         *string                `json:"meta_title"`
	MetaDescription   *string                `json:"meta_description"`
	OrderIndex        int                    `json:"order_index"`
	ProjectTypeID     *string                `json:"project_type_id"`
	ServiceIDs        []string               `json:"service_ids"`
	Categories        []CategoryConditionDTO `json:"categories"`
	ClientName        string                 `json:"client_name"`
	Location          string                 `json:"location"`
	CompletedAt       *time.Time             `json:"completed_at"`
	TestimonialQuote  string                 `json:"testimonial_quote"`
	TestimonialAuthor string                 `json:"testimonial_author"`
	Facts             FactsDTO               `json:"facts"`
}

type UpdateProjectRequest struct {
	TopicLabels       []string                `json:"topic_labels"`
	Title             *string                 `json:"title"`
	ShortTitle        *string                 `json:"short_title"`
	TitleAlign        *string                 `json:"title_align"`
	Slug              *string                 `json:"slug"`
	Description       json.RawMessage         `json:"description"`
	Images            []ImageAssetDTO         `json:"images"`
	IsFeatured        *bool                   `json:"is_featured"`
	IsPublished       *bool                   `json:"is_published"`
	MetaTitle         *string                 `json:"meta_title"`
	MetaDescription   *string                 `json:"meta_description"`
	OrderIndex        *int                    `json:"order_index"`
	ProjectTypeID     *string                 `json:"project_type_id"`
	ServiceIDs        *[]string               `json:"service_ids"`
	Categories        *[]CategoryConditionDTO `json:"categories"`
	ClientName        *string                 `json:"client_name"`
	Location          *string                 `json:"location"`
	CompletedAt       *time.Time              `json:"completed_at"`
	TestimonialQuote  *string                 `json:"testimonial_quote"`
	TestimonialAuthor *string                 `json:"testimonial_author"`
	Facts             *FactsDTO               `json:"facts"`
}

func toCreateProjectInput(req CreateProjectRequest) domain.CreateProjectInput {
	return domain.CreateProjectInput{
		TopicLabels:       req.TopicLabels,
		Title:             req.Title,
		ShortTitle:        req.ShortTitle,
		TitleAlign:        req.TitleAlign,
		Slug:              req.Slug,
		Description:       req.Description,
		Images:            toImageAssetDomainList(req.Images),
		IsFeatured:        req.IsFeatured,
		IsPublished:       req.IsPublished,
		MetaTitle:         req.MetaTitle,
		MetaDescription:   req.MetaDescription,
		OrderIndex:        req.OrderIndex,
		ProjectTypeID:     req.ProjectTypeID,
		ServiceIDs:        req.ServiceIDs,
		Categories:        toCategoryConditionDomainList(req.Categories),
		ClientName:        req.ClientName,
		Location:          req.Location,
		CompletedAt:       req.CompletedAt,
		TestimonialQuote:  req.TestimonialQuote,
		TestimonialAuthor: req.TestimonialAuthor,
		Facts:             req.Facts.toDomain(),
	}
}

func toUpdateProjectInput(id string, req UpdateProjectRequest) domain.UpdateProjectInput {
	input := domain.UpdateProjectInput{
		ID:                id,
		TopicLabels:       req.TopicLabels,
		Title:             req.Title,
		ShortTitle:        req.ShortTitle,
		TitleAlign:        req.TitleAlign,
		Slug:              req.Slug,
		Description:       req.Description,
		Images:            toImageAssetDomainList(req.Images),
		IsFeatured:        req.IsFeatured,
		IsPublished:       req.IsPublished,
		MetaTitle:         req.MetaTitle,
		MetaDescription:   req.MetaDescription,
		OrderIndex:        req.OrderIndex,
		ProjectTypeID:     req.ProjectTypeID,
		ServiceIDs:        req.ServiceIDs,
		Categories:        toCategoryConditionDomainPtr(req.Categories),
		ClientName:        req.ClientName,
		Location:          req.Location,
		CompletedAt:       req.CompletedAt,
		TestimonialQuote:  req.TestimonialQuote,
		TestimonialAuthor: req.TestimonialAuthor,
	}
	if req.Facts != nil {
		facts := req.Facts.toDomain()
		input.Facts = &facts
	}
	return input
}
