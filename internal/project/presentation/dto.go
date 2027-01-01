package presentation

import "github.com/u-huey/elc-go/internal/project/domain"

type adjacentProjectResponse struct {
	Title string `json:"title"`
	Slug  string `json:"slug"`
}

type adjacentProjectsResponse struct {
	Prev *adjacentProjectResponse `json:"prev"`
	Next *adjacentProjectResponse `json:"next"`
}

func toAdjacentProjectResponse(a *domain.AdjacentProject) *adjacentProjectResponse {
	if a == nil {
		return nil
	}
	return &adjacentProjectResponse{Title: a.Title, Slug: a.Slug}
}

type categoryRefResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

func toCategoryRefResponseList(refs []domain.CategoryRef) []categoryRefResponse {
	result := make([]categoryRefResponse, len(refs))
	for i, c := range refs {
		result[i] = categoryRefResponse{ID: c.ID, Name: c.Name, Slug: c.Slug}
	}
	return result
}

type countResponse struct {
	Count int `json:"count"`
}
