package auth

import (
	"net/http"
	"strings"

	"openai-proxy/internal/config"
)

// SetAuthHeaders sets Anthropic authentication headers on the outgoing request.
// If cfg.APIKey is set, it takes priority. Otherwise the key is extracted
// from the client request (Authorization Bearer or x-api-key header).
// auth_mode can come from config or be derived from the client request.
func SetAuthHeaders(req *http.Request, clientReq *http.Request, cfg *config.Config) {
	apiKey := cfg.APIKey
	authMode := cfg.AuthMode

	// Fallback to client-provided key if config key is empty
	if apiKey == "" {
		if bearer := clientReq.Header.Get("Authorization"); strings.HasPrefix(bearer, "Bearer ") {
			apiKey = strings.TrimPrefix(bearer, "Bearer ")
		} else if xKey := clientReq.Header.Get("x-api-key"); xKey != "" {
			apiKey = xKey
		}
	}

	// Derive auth mode from client request if not set in config
	if authMode == "" {
		if clientReq.Header.Get("Authorization") != "" {
			authMode = "bearer"
		} else if clientReq.Header.Get("x-api-key") != "" {
			authMode = "x-api-key"
		}
	}

	switch authMode {
	case "bearer":
		req.Header.Set("Authorization", "Bearer "+apiKey)
	case "x-api-key":
		req.Header.Set("x-api-key", apiKey)
		req.Header.Set("anthropic-version", "2023-06-01")
	}
}
