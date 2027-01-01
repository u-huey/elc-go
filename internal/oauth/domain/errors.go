package domain

import "net/http"

type OAuthError struct {
	Status      int
	Code        string
	Description string
}

func (e *OAuthError) Error() string {
	return e.Code + ": " + e.Description
}

func InvalidRedirectURI(description string) *OAuthError {
	return &OAuthError{http.StatusBadRequest, "invalid_redirect_uri", description}
}

func InvalidClientMetadata(description string) *OAuthError {
	return &OAuthError{http.StatusBadRequest, "invalid_client_metadata", description}
}

func InvalidClient(description string) *OAuthError {
	return &OAuthError{http.StatusBadRequest, "invalid_client", description}
}

func InvalidRequest(description string) *OAuthError {
	return &OAuthError{http.StatusBadRequest, "invalid_request", description}
}

func InvalidGrant() *OAuthError {
	return &OAuthError{http.StatusBadRequest, "invalid_grant", "the code or refresh token is not valid"}
}

func InvalidTarget() *OAuthError {
	return &OAuthError{http.StatusBadRequest, "invalid_target", "resource is not served here"}
}

func UnsupportedGrantType() *OAuthError {
	return &OAuthError{http.StatusBadRequest, "unsupported_grant_type", "use authorization_code or refresh_token"}
}

func TooManyRequests() *OAuthError {
	return &OAuthError{http.StatusTooManyRequests, "temporarily_unavailable", "please try again later"}
}
