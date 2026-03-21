package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	config "go-prototype/pkg"
)

func TestOAuth2MiddlewareRejectsMissingBearerToken(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	introspectionServer := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("introspection endpoint should not be called when Authorization header is missing")
	}))
	defer introspectionServer.Close()

	middleware := newOAuth2Middleware(logger, config.OAuth2Config{
		Enabled:          true,
		IntrospectionURL: introspectionServer.URL,
	})

	handler := middleware.wrap(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("request must not reach protected handler")
	}))

	request := httptest.NewRequest(http.MethodGet, "/hello", nil)
	responseRecorder := httptest.NewRecorder()
	handler.ServeHTTP(responseRecorder, request)

	if responseRecorder.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", responseRecorder.Code)
	}
}

func TestOAuth2MiddlewareLogsRequestIDOnUnauthorized(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	middleware := newOAuth2Middleware(logger, config.OAuth2Config{Enabled: true})

	handler := middleware.wrap(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("request must not reach protected handler")
	}))

	request := httptest.NewRequest(http.MethodGet, "/repository-data", nil)
	request = request.WithContext(context.WithValue(request.Context(), requestIDContextKey{}, "req-oauth-1"))
	responseRecorder := httptest.NewRecorder()
	handler.ServeHTTP(responseRecorder, request)

	if responseRecorder.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", responseRecorder.Code)
	}

	if !strings.Contains(logs.String(), "\"request_id\":\"req-oauth-1\"") {
		t.Fatalf("expected request_id in oauth2 logs, got %q", logs.String())
	}
}

func TestOAuth2MiddlewareAllowsValidToken(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	introspectionServer := httptest.NewServer(http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost {
			t.Fatalf("expected POST introspection request, got %s", request.Method)
		}

		responseWriter.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(responseWriter).Encode(map[string]any{
			"active": true,
			"scope":  "read repository",
		})
	}))
	defer introspectionServer.Close()

	middleware := newOAuth2Middleware(logger, config.OAuth2Config{
		Enabled:          true,
		IntrospectionURL: introspectionServer.URL,
		RequiredScopes:   []string{"read"},
	})

	hitProtectedHandler := false
	handler := middleware.wrap(http.HandlerFunc(func(responseWriter http.ResponseWriter, _ *http.Request) {
		hitProtectedHandler = true
		responseWriter.WriteHeader(http.StatusOK)
	}))

	request := httptest.NewRequest(http.MethodGet, "/repository-data", nil)
	request.Header.Set("Authorization", "Bearer valid-token")
	responseRecorder := httptest.NewRecorder()
	handler.ServeHTTP(responseRecorder, request)

	if responseRecorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", responseRecorder.Code)
	}
	if !hitProtectedHandler {
		t.Fatal("expected request to reach protected handler")
	}
}

func TestOAuth2MiddlewareSkipsHealthRoute(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	middleware := newOAuth2Middleware(logger, config.OAuth2Config{Enabled: true})

	hitHandler := false
	handler := middleware.wrap(http.HandlerFunc(func(responseWriter http.ResponseWriter, _ *http.Request) {
		hitHandler = true
		responseWriter.WriteHeader(http.StatusOK)
	}))

	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	responseRecorder := httptest.NewRecorder()
	handler.ServeHTTP(responseRecorder, request)

	if responseRecorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", responseRecorder.Code)
	}
	if !hitHandler {
		t.Fatal("expected health route to bypass oauth middleware")
	}
}
