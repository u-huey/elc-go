package application

import (
	"encoding/json"

	"github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
)

type Service struct {
	store     domain.Store
	approvers domain.Approvers
	modules   map[string]domain.Module
}

func NewService(store domain.Store, approvers domain.Approvers) *Service {
	return &Service{store: store, approvers: approvers, modules: map[string]domain.Module{}}
}

func (s *Service) Register(entityType string, m domain.Module) {
	s.modules[entityType] = m
}

func (s *Service) normalize(entityType string, action domain.Action, payload json.RawMessage) (json.RawMessage, error) {
	if n, ok := s.modules[entityType].(domain.Normalizer); ok {
		return n.Normalize(action, payload)
	}
	return payload, nil
}

func (s *Service) module(entityType string) (domain.Module, error) {
	m, ok := s.modules[entityType]
	if !ok {
		return nil, apperr.NewValidationError("loại nội dung không đi qua pool: "+entityType, nil)
	}
	return m, nil
}
