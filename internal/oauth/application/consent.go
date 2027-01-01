package application

import (
	"context"
	"slices"

	authdomain "github.com/u-huey/elc-go/internal/auth/domain"
	"github.com/u-huey/elc-go/internal/oauth/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
)

type Consent struct {
	config Config
	repo   domain.RequestRepository
}

func NewConsent(config Config, repo domain.RequestRepository) *Consent {
	return &Consent{config: config, repo: repo}
}

func (c *Consent) Pending(ctx context.Context, id, userID string) (domain.PendingRequest, error) {
	if err := requireStaff(ctx, c.repo, userID); err != nil {
		return domain.PendingRequest{}, err
	}
	request, err := c.repo.PendingRequest(ctx, id)
	if err != nil {
		return domain.PendingRequest{}, err
	}
	if request == nil {
		return domain.PendingRequest{}, apperr.NewNotFoundError("request")
	}
	return *request, nil
}

func (c *Consent) Approve(ctx context.Context, id, userID string, allowWrite bool) (redirectURL string, err error) {
	pending, err := c.Pending(ctx, id, userID)
	if err != nil {
		return "", err
	}
	granted := []string{domain.ReadScope}
	if allowWrite {
		if !c.config.WritesEnabled || !slices.Contains(pending.Scopes, domain.WriteScope) {
			return "", apperr.NewValidationError("write access is not available for this request", nil)
		}
		granted = append(granted, domain.WriteScope)
	}
	code, codeHash, err := authdomain.GenerateSecureToken()
	if err != nil {
		return "", err
	}
	request, err := c.repo.ApproveRequest(ctx, id, userID, granted, codeHash, domain.CodeTTL)
	return c.answer(request, err, map[string]string{"code": code})
}

func (c *Consent) Deny(ctx context.Context, id, userID string) (redirectURL string, err error) {
	if err := requireStaff(ctx, c.repo, userID); err != nil {
		return "", err
	}
	request, err := c.repo.DenyRequest(ctx, id, userID)
	return c.answer(request, err, map[string]string{"error": "access_denied"})
}

func (c *Consent) answer(request *domain.AuthRequest, err error, params map[string]string) (string, error) {
	if err != nil {
		return "", err
	}
	if request == nil {
		return "", apperr.NewNotFoundError("request")
	}
	return request.Callback(c.config.PublicURL, params), nil
}
