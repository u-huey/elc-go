package infrastructure

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/u-huey/elc-go/internal/oauth/domain"
)

const documentURL = "https://claude.ai/oauth/client"

func fetchFrom(t *testing.T, clientID string, respond http.HandlerFunc) (meta domain.ClientMetadata, requests int, err error) {
	t.Helper()
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		respond(w, r)
	}))
	defer server.Close()
	fetcher := NewDocumentFetcher()
	fetcher.client.Transport = &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return new(net.Dialer).DialContext(ctx, network, server.Listener.Addr().String())
		},
	}
	meta, err = fetcher.Fetch(context.Background(), clientID)
	return meta, requests, err
}

func document(w http.ResponseWriter, _ *http.Request) {
	_, _ = w.Write([]byte(`{"client_id":"` + documentURL + `","client_name":"Claude","redirect_uris":["http://localhost/callback"]}`))
}

func TestFetchReadsDocument(t *testing.T) {
	meta, _, err := fetchFrom(t, documentURL, document)
	if err != nil || meta.ClientID != documentURL || meta.Name != "Claude" {
		t.Fatalf("meta = %+v, err = %v", meta, err)
	}
}

func TestFetchNeverCallsOtherAddresses(t *testing.T) {
	for _, clientID := range []string{
		"https://evil.com/client",
		"https://claude.ai.evil.com/client",
		"https://claude.ai@evil.com/client",
		"https://evil.com#claude.ai/client",
		"https://claude.ai:8443/client",
		"https://127.0.0.1/client",
		"http://claude.ai/client",
		"https://claude.ai",
		"https://claude.ai/",
		"https://claude.ai/a/../client",
		"https://claude.ai/a/%2e%2e/client",
		"https://claude.ai/client?next=1",
		"https://claude.ai/client#part",
		"https://claude.ai/" + strings.Repeat("a", maxDocumentURLLength),
	} {
		_, requests, err := fetchFrom(t, clientID, document)
		if err == nil || requests != 0 {
			t.Errorf("%s: err = %v, requests = %d", clientID, err, requests)
		}
	}
}

func TestFetchRejectsResponses(t *testing.T) {
	cases := map[string]http.HandlerFunc{
		"redirect": func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/other" {
				document(w, r)
				return
			}
			http.Redirect(w, r, "/other", http.StatusFound)
		},
		"not found": func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(404); document(w, r) },
		"not json":  func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("<html>")) },
		"too large": func(w http.ResponseWriter, r *http.Request) {
			document(w, r)
			_, _ = w.Write([]byte(strings.Repeat(" ", maxDocumentBytes)))
		},
	}
	for name, respond := range cases {
		t.Run(name, func(t *testing.T) {
			_, requests, err := fetchFrom(t, documentURL, respond)
			var oauthErr *domain.OAuthError
			if !errors.As(err, &oauthErr) || oauthErr.Code != "invalid_client" || requests != 1 {
				t.Fatalf("err = %v, requests = %d", err, requests)
			}
		})
	}
}
