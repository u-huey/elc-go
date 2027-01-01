package domain

import (
	"slices"
	"strings"
	"unicode"
)

const (
	ReadScope  = "elc.read"
	WriteScope = "elc.write"

	maxRedirectURIs  = 10
	maxClientNameLen = 200
	unnamedClient    = "Ứng dụng không tên"
)

type ClientSource string

const (
	RegisteredClient ClientSource = "dcr"
	DocumentClient   ClientSource = "cimd"
)

type Client struct {
	ID           string
	Source       ClientSource
	Name         string
	RedirectURIs []string
}

type ClientMetadata struct {
	ClientID             string   `json:"client_id"`
	Name                 string   `json:"client_name"`
	RedirectURIs         []string `json:"redirect_uris"`
	GrantTypes           []string `json:"grant_types"`
	ResponseTypes        []string `json:"response_types"`
	AuthMethod           string   `json:"token_endpoint_auth_method"`
	SupportedAuthMethods []string `json:"token_endpoint_auth_methods_supported"`
}

func NewRegisteredClient(id string, meta ClientMetadata) (Client, error) {
	if len(meta.RedirectURIs) == 0 || len(meta.RedirectURIs) > maxRedirectURIs {
		return Client{}, InvalidRedirectURI("between 1 and 10 redirect_uris are required")
	}
	for _, uri := range meta.RedirectURIs {
		if !AllowedRedirect(uri) {
			return Client{}, InvalidRedirectURI("redirect_uri is not allowed")
		}
	}
	if err := meta.checkFlow(); err != nil {
		return Client{}, err
	}
	return Client{ID: id, Source: RegisteredClient, Name: cleanName(meta.Name), RedirectURIs: meta.RedirectURIs}, nil
}

func NewDocumentClient(id string, meta ClientMetadata) (Client, error) {
	if meta.ClientID != id {
		return Client{}, InvalidClient("client_id in the metadata document does not match its URL")
	}
	var allowed []string
	for _, uri := range meta.RedirectURIs {
		if AllowedRedirect(uri) && len(allowed) < maxRedirectURIs {
			allowed = append(allowed, uri)
		}
	}
	if len(allowed) == 0 {
		return Client{}, InvalidRedirectURI("the metadata document has no allowed redirect_uri")
	}
	if err := meta.checkFlow(); err != nil {
		return Client{}, err
	}
	return Client{ID: id, Source: DocumentClient, Name: cleanName(meta.Name), RedirectURIs: allowed}, nil
}

func (m ClientMetadata) checkFlow() error {
	if len(m.GrantTypes) > 0 && !slices.Contains(m.GrantTypes, "authorization_code") {
		return InvalidClientMetadata("grant_types must include authorization_code")
	}
	if len(m.ResponseTypes) > 0 && !slices.Contains(m.ResponseTypes, "code") {
		return InvalidClientMetadata("response_types must include code")
	}
	public := m.AuthMethod == "none" || slices.Contains(m.SupportedAuthMethods, "none") ||
		(m.AuthMethod == "" && len(m.SupportedAuthMethods) == 0)
	if !public {
		return InvalidClientMetadata("only public clients are supported, use token_endpoint_auth_method none")
	}
	return nil
}

func cleanName(name string) string {
	printable := strings.Map(func(r rune) rune {
		if unicode.IsPrint(r) {
			return r
		}
		return -1
	}, name)
	runes := []rune(strings.TrimSpace(printable))
	if len(runes) == 0 {
		return unnamedClient
	}
	return string(runes[:min(len(runes), maxClientNameLen)])
}
