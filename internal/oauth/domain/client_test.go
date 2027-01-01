package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestAllowedRedirect(t *testing.T) {
	cases := map[string]bool{
		"https://claude.ai/api/mcp/auth_callback":           true,
		"https://claude.com/api/mcp/auth_callback":          true,
		"http://localhost/callback":                         true,
		"http://127.0.0.1:53123/callback":                   true,
		"http://[::1]:8080/callback":                        true,
		"https://claude.ai/api/mcp/auth_callback/":          false,
		"https://claude.ai/api/mcp/auth_callback?next=evil": false,
		"https://claude.ai.evil.com/api/mcp/auth_callback":  false,
		"https://evil.com/callback":                         false,
		"http://claude.ai/api/mcp/auth_callback":            false,
		"http://localhost.evil.com/callback":                false,
		"http://localhost@evil.com/callback":                false,
		"http://evil.com@localhost/callback":                false,
		"http://localhost\\@evil.com/callback":              false,
		"http://127.0.0.1.evil.com/callback":                false,
		"http://localhost/callback#fragment":                false,
		"http://localhost/callback#":                        false,
		"http://localhost:0/callback":                       false,
		"http://localhost:65536/callback":                   false,
		"http://localhost:/callback":                        false,
		"http://localhost:65535/callback":                   true,
		"https://localhost/callback":                        false,
		"javascript:alert(1)":                               false,
		"//localhost/callback":                              false,
		"":                                                  false,
	}
	for uri, want := range cases {
		if got := AllowedRedirect(uri); got != want {
			t.Errorf("AllowedRedirect(%q) = %v, want %v", uri, got, want)
		}
	}
}

func TestNewRegisteredClientRejects(t *testing.T) {
	local := []string{"http://localhost/callback"}
	cases := map[string]struct {
		meta ClientMetadata
		code string
	}{
		"no redirect":          {ClientMetadata{}, "invalid_redirect_uri"},
		"one foreign redirect": {ClientMetadata{RedirectURIs: append([]string{"https://evil.com/cb"}, local...)}, "invalid_redirect_uri"},
		"confidential client":  {ClientMetadata{RedirectURIs: local, AuthMethod: "client_secret_post"}, "invalid_client_metadata"},
		"other grant":          {ClientMetadata{RedirectURIs: local, GrantTypes: []string{"client_credentials"}}, "invalid_client_metadata"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := NewRegisteredClient("id", c.meta)
			var oauthErr *OAuthError
			if !errors.As(err, &oauthErr) || oauthErr.Code != c.code {
				t.Fatalf("err = %v, want %s", err, c.code)
			}
		})
	}
}

func TestClientNameCannotHideText(t *testing.T) {
	client, err := NewRegisteredClient("id", ClientMetadata{
		Name:         " Cla\u202eu\u200bde\n\x00" + strings.Repeat("ế", 300),
		RedirectURIs: []string{"http://localhost/callback"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := "Claude" + strings.Repeat("ế", 194); client.Name != want {
		t.Fatalf("name = %q", client.Name)
	}
}

func TestNewDocumentClient(t *testing.T) {
	const id = "https://claude.ai/oauth/client"
	client, err := NewDocumentClient(id, ClientMetadata{
		ClientID: id, RedirectURIs: []string{"https://evil.com/cb", "http://localhost/callback"},
		AuthMethod: "private_key_jwt", SupportedAuthMethods: []string{"none", "private_key_jwt"},
	})
	if err != nil || len(client.RedirectURIs) != 1 || client.RedirectURIs[0] != "http://localhost/callback" {
		t.Fatalf("client = %+v, err = %v", client, err)
	}
	for name, meta := range map[string]ClientMetadata{
		"other client_id": {ClientID: id + "2", RedirectURIs: []string{"http://localhost/callback"}},
		"foreign only":    {ClientID: id, RedirectURIs: []string{"https://evil.com/cb"}},
		"key only":        {ClientID: id, RedirectURIs: []string{"http://localhost/callback"}, AuthMethod: "private_key_jwt"},
	} {
		if _, err := NewDocumentClient(id, meta); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
