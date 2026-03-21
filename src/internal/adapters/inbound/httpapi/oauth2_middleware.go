package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	config "go-prototype/pkg"
)

type oauth2Middleware struct {
	logger    *slog.Logger
	enabled   bool
	required  []string
	validator oauth2TokenValidator
}

type oauth2TokenValidator interface {
	Validate(ctx context.Context, token string, requiredScopes []string) error
}

type oauth2IntrospectionValidator struct {
	introspectionURL string
	clientID         string
	clientSecret     string
	httpClient       *http.Client
}

type tokenIntrospectionResponse struct {
	Active bool   `json:"active"`
	Scope  string `json:"scope"`
	Exp    int64  `json:"exp"`
}

func newOAuth2Middleware(logger *slog.Logger, cfg config.OAuth2Config) oauth2Middleware {
	validator := oauth2IntrospectionValidator{
		introspectionURL: cfg.IntrospectionURL,
		clientID:         cfg.ClientID,
		clientSecret:     cfg.ClientSecret,
		httpClient:       &http.Client{Timeout: 3 * time.Second},
	}

	return oauth2Middleware{
		logger:    logger,
		enabled:   cfg.Enabled,
		required:  cfg.RequiredScopes,
		validator: validator,
	}
}

func (middleware oauth2Middleware) wrap(next http.Handler) http.Handler {
	if !middleware.enabled {
		return next
	}

	return http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
		requestID := requestIDFromContext(request.Context())
		if requestID == "" {
			requestID = request.Header.Get(requestIDHeader)
		}

		if request.URL.Path == "/health" {
			next.ServeHTTP(responseWriter, request)
			return
		}

		token, err := extractBearerToken(request.Header.Get("Authorization"))
		if err != nil {
			middleware.logger.Warn("oauth2 token validation failed", "error", err, "request_id", requestID, "method", request.Method, "path", request.URL.Path)
			writeUnauthorized(responseWriter)
			return
		}

		if err := middleware.validator.Validate(request.Context(), token, middleware.required); err != nil {
			middleware.logger.Warn("oauth2 token validation failed", "error", err, "request_id", requestID, "method", request.Method, "path", request.URL.Path)
			writeUnauthorized(responseWriter)
			return
		}

		next.ServeHTTP(responseWriter, request)
	})
}

func (validator oauth2IntrospectionValidator) Validate(ctx context.Context, token string, requiredScopes []string) error {
	if strings.TrimSpace(validator.introspectionURL) == "" {
		return errors.New("introspection url is required")
	}

	payload := url.Values{}
	payload.Set("token", token)

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, validator.introspectionURL, strings.NewReader(payload.Encode()))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if validator.clientID != "" {
		request.SetBasicAuth(validator.clientID, validator.clientSecret)
	}

	response, err := validator.httpClient.Do(request)
	if err != nil {
		return err
	}
	defer func() {
		_ = response.Body.Close()
	}()

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return errors.New("introspection endpoint returned non-success status")
	}

	var tokenResponse tokenIntrospectionResponse
	if err := json.NewDecoder(response.Body).Decode(&tokenResponse); err != nil {
		return err
	}

	if !tokenResponse.Active {
		return errors.New("token is not active")
	}

	if tokenResponse.Exp > 0 && time.Now().Unix() >= tokenResponse.Exp {
		return errors.New("token is expired")
	}

	if len(requiredScopes) > 0 && !hasRequiredScopes(tokenResponse.Scope, requiredScopes) {
		return errors.New("token does not contain required scopes")
	}

	return nil
}

func hasRequiredScopes(rawScopes string, required []string) bool {
	tokenScopes := make(map[string]struct{})
	for _, scope := range strings.Fields(rawScopes) {
		tokenScopes[scope] = struct{}{}
	}

	for _, requiredScope := range required {
		scope := strings.TrimSpace(requiredScope)
		if scope == "" {
			continue
		}
		if _, exists := tokenScopes[scope]; !exists {
			return false
		}
	}

	return true
}

func extractBearerToken(authorizationHeader string) (string, error) {
	parts := strings.Fields(strings.TrimSpace(authorizationHeader))
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return "", errors.New("invalid authorization header")
	}
	if parts[1] == "" {
		return "", errors.New("empty bearer token")
	}
	return parts[1], nil
}

func writeUnauthorized(responseWriter http.ResponseWriter) {
	responseWriter.Header().Set("Content-Type", "application/json")
	responseWriter.WriteHeader(http.StatusUnauthorized)
	_ = json.NewEncoder(responseWriter).Encode(map[string]string{"error": "unauthorized"})
}
