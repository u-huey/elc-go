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

func TemporarilyUnavailable(status int) *OAuthError {
	return &OAuthError{status, "temporarily_unavailable", "please try again later"}
}
