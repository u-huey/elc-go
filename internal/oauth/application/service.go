package application

import (
	"context"

	authdomain "github.com/u-huey/elc-go/internal/auth/domain"
	"github.com/u-huey/elc-go/internal/oauth/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
)

type Service struct {
	repo domain.Repository
}

func NewService(repo domain.Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Authenticate(ctx context.Context, rawToken string) (domain.Identity, error) {
	identity, err := s.repo.IdentityByAccessToken(ctx, authdomain.HashToken(rawToken))
	if err != nil {
		return domain.Identity{}, err
	}
	if identity == nil {
		return domain.Identity{}, apperr.NewUnauthorizedError("invalid access token")
	}
	return *identity, nil
}

func (s *Service) RecordAudit(ctx context.Context, entry domain.AuditEntry) error {
	return s.repo.AddAudit(ctx, entry)
}
