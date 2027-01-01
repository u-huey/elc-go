package infrastructure

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/u-huey/elc-go/internal/oauth/domain"
)

type countingSource struct {
	calls int
	err   error
}

func (s *countingSource) Fetch(_ context.Context, clientID string) (domain.ClientMetadata, error) {
	s.calls++
	return domain.ClientMetadata{ClientID: clientID}, s.err
}

func TestDocumentCache(t *testing.T) {
	source := &countingSource{err: errors.New("down")}
	cache := NewDocumentCache(source)
	fetch := func(id string) { _, _ = cache.Fetch(context.Background(), id) }

	fetch("a")
	source.err = nil
	fetch("a")
	fetch("a")
	if source.calls != 2 {
		t.Fatalf("failures must be retried and successes kept: %d calls", source.calls)
	}
	cache.documents["a"] = cachedDocument{expiresAt: time.Now().Add(-time.Second)}
	fetch("a")
	if source.calls != 3 {
		t.Fatalf("an expired document must be fetched again: %d calls", source.calls)
	}
	for i := range 3 * maxCachedDocuments {
		fetch(fmt.Sprint(i))
	}
	if len(cache.documents) > maxCachedDocuments {
		t.Fatalf("cache grew to %d", len(cache.documents))
	}
}
