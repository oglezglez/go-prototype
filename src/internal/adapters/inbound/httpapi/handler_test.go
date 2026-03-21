package httpapi

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"go-prototype/internal/adapters/outbound/mockrepo"
	"go-prototype/internal/core/domain"
	"go-prototype/internal/core/service"
	config "go-prototype/pkg"
)

func newTestHandler() http.Handler {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	repositoryService := service.NewRepositoryService(mockrepo.NewRepository())
	return NewHandler(
		logger,
		service.NewGreetingService("go-prototype", "Hello", "World"),
		service.NewHealthService("go-prototype"),
		repositoryService,
		config.OAuth2Config{Enabled: false},
	)
}

func TestHandlerHelloEndpoint(t *testing.T) {
	handler := newTestHandler()

	request := httptest.NewRequest(http.MethodGet, "/hello?name=Oscar", nil)
	responseRecorder := httptest.NewRecorder()

	handler.ServeHTTP(responseRecorder, request)

	if responseRecorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", responseRecorder.Code)
	}

	var greeting domain.Greeting
	if err := json.NewDecoder(responseRecorder.Body).Decode(&greeting); err != nil {
		t.Fatalf("expected valid json response, got error %v", err)
	}

	if greeting.Message != "Hello, Oscar!" {
		t.Fatalf("expected greeting message Hello, Oscar!, got %q", greeting.Message)
	}
}

func TestHandlerHealthEndpoint(t *testing.T) {
	handler := newTestHandler()

	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	responseRecorder := httptest.NewRecorder()

	handler.ServeHTTP(responseRecorder, request)

	if responseRecorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", responseRecorder.Code)
	}

	var health domain.Health
	if err := json.NewDecoder(responseRecorder.Body).Decode(&health); err != nil {
		t.Fatalf("expected valid json response, got error %v", err)
	}

	if health.Status != "ok" {
		t.Fatalf("expected health status ok, got %q", health.Status)
	}
}

func TestHandlerHelloEndpointUsesDefaultName(t *testing.T) {
	handler := newTestHandler()

	request := httptest.NewRequest(http.MethodGet, "/hello", nil)
	responseRecorder := httptest.NewRecorder()

	handler.ServeHTTP(responseRecorder, request)

	if responseRecorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", responseRecorder.Code)
	}

	var greeting domain.Greeting
	if err := json.NewDecoder(responseRecorder.Body).Decode(&greeting); err != nil {
		t.Fatalf("expected valid json response, got error %v", err)
	}

	if greeting.Name != "World" {
		t.Fatalf("expected default name World, got %q", greeting.Name)
	}
}

func TestHandlerRepositoryDataEndpoint(t *testing.T) {
	handler := newTestHandler()

	request := httptest.NewRequest(http.MethodGet, "/repository-data", nil)
	responseRecorder := httptest.NewRecorder()

	handler.ServeHTTP(responseRecorder, request)

	if responseRecorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", responseRecorder.Code)
	}

	var items []domain.RepositoryItem
	if err := json.NewDecoder(responseRecorder.Body).Decode(&items); err != nil {
		t.Fatalf("expected valid json response, got error %v", err)
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 repository items, got %d", len(items))
	}
}
