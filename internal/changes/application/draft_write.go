package application

import (
	"context"

	"github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/platform/db"
)

func (s *Service) WriteDraft(ctx context.Context, actor string, write func(domain.Repository, db.Querier) error) error {
	return s.store.InTx(ctx, func(repo domain.Repository, q db.Querier) error {
		if err := repo.LockAuthor(ctx, actor); err != nil {
			return err
		}
		usage, err := repo.MCPUsage(ctx, actor)
		if err != nil {
			return err
		}
		if err := usage.Check(false); err != nil {
			return err
		}
		if err := write(repo, q); err != nil {
			return err
		}
		return repo.CountDraftWrite(ctx, actor)
	})
}
