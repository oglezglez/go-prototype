package httpapi

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRequestLoggingMiddlewareLogsRequestAndResponse(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	middleware := newRequestLoggingMiddleware(logger)

	handler := middleware.wrap(http.HandlerFunc(func(responseWriter http.ResponseWriter, _ *http.Request) {
		responseWriter.WriteHeader(http.StatusCreated)
		_, _ = responseWriter.Write([]byte("created"))
	}))

	request := httptest.NewRequest(http.MethodPost, "/repository-data", nil)
	request.Header.Set(requestIDHeader, "req-123")
	responseRecorder := httptest.NewRecorder()
	handler.ServeHTTP(responseRecorder, request)

	if responseRecorder.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", responseRecorder.Code)
	}

	if responseRecorder.Header().Get(requestIDHeader) != "req-123" {
		t.Fatalf("expected %s header req-123, got %q", requestIDHeader, responseRecorder.Header().Get(requestIDHeader))
	}

	logOutput := logs.String()
	if !strings.Contains(logOutput, "http request completed") {
		t.Fatalf("expected request completion log, got %q", logOutput)
	}
	if !strings.Contains(logOutput, "\"method\":\"POST\"") {
		t.Fatalf("expected method in logs, got %q", logOutput)
	}
	if !strings.Contains(logOutput, "\"status\":201") {
		t.Fatalf("expected status in logs, got %q", logOutput)
	}
	if !strings.Contains(logOutput, "\"request_id\":\"req-123\"") {
		t.Fatalf("expected request_id in logs, got %q", logOutput)
	}
}

func TestRequestLoggingMiddlewareGeneratesRequestIDWhenMissing(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	middleware := newRequestLoggingMiddleware(logger)

	handler := middleware.wrap(http.HandlerFunc(func(responseWriter http.ResponseWriter, _ *http.Request) {
		responseWriter.WriteHeader(http.StatusOK)
	}))

	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	responseRecorder := httptest.NewRecorder()
	handler.ServeHTTP(responseRecorder, request)

	requestID := responseRecorder.Header().Get(requestIDHeader)
	if requestID == "" {
		t.Fatalf("expected generated %s header", requestIDHeader)
	}

	if !strings.Contains(logs.String(), "\"request_id\":") {
		t.Fatalf("expected request_id in logs, got %q", logs.String())
	}
}
