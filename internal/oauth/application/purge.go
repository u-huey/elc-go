package application

import (
	"context"
	"time"

	"github.com/u-huey/elc-go/internal/oauth/domain"
)

func RunPurge(ctx context.Context, purger domain.Purger, every time.Duration, onError func(error)) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		if err := purger.Purge(ctx); err != nil && ctx.Err() == nil {
			onError(err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
