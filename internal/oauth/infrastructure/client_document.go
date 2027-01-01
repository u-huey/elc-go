package infrastructure

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"path"
	"slices"
	"time"

	"github.com/u-huey/elc-go/internal/oauth/domain"
)

const (
	maxDocumentBytes     = 64 << 10
	maxDocumentURLLength = 500
	documentTimeout      = 5 * time.Second
)

var documentHosts = []string{"claude.ai", "claude.com", "chatgpt.com"}

type DocumentFetcher struct {
	client *http.Client
}

var _ domain.DocumentFetcher = (*DocumentFetcher)(nil)

func NewDocumentFetcher() *DocumentFetcher {
	return &DocumentFetcher{client: &http.Client{
		Timeout:       documentTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

func (f *DocumentFetcher) Fetch(ctx context.Context, clientID string) (domain.ClientMetadata, error) {
	var meta domain.ClientMetadata
	if !isDocumentURL(clientID) {
		return meta, domain.InvalidClient("client_id URL is not allowed")
	}
	unreadable := domain.InvalidClient("client metadata document could not be read")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, clientID, nil)
	if err != nil {
		return meta, unreadable
	}
	req.Header.Set("Accept", "application/json")
	res, err := f.client.Do(req)
	if err != nil {
		return meta, unreadable
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, maxDocumentBytes+1))
	if err != nil || res.StatusCode != http.StatusOK || len(body) > maxDocumentBytes || json.Unmarshal(body, &meta) != nil {
		return domain.ClientMetadata{}, unreadable
	}
	return meta, nil
}

func isDocumentURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && len(raw) <= maxDocumentURLLength && raw == "https://"+u.Host+u.Path &&
		slices.Contains(documentHosts, u.Host) && len(u.Path) > 1 && path.Clean(u.Path) == u.Path
}
