package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"go-prototype/internal/core/ports/inbound"
	config "go-prototype/pkg"
)

type Handler struct {
	logger            *slog.Logger
	greetingUseCase   inbound.GreetingUseCase
	healthUseCase     inbound.HealthUseCase
	repositoryUseCase inbound.RepositoryUseCase
}

func NewHandler(logger *slog.Logger, greetingUseCase inbound.GreetingUseCase, healthUseCase inbound.HealthUseCase, repositoryUseCase inbound.RepositoryUseCase, oauth2Cfg config.OAuth2Config) http.Handler {
	handler := Handler{
		logger:            logger,
		greetingUseCase:   greetingUseCase,
		healthUseCase:     healthUseCase,
		repositoryUseCase: repositoryUseCase,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handler.handleHealth)
	mux.HandleFunc("GET /hello", handler.handleHello)
	mux.HandleFunc("GET /repository-data", handler.handleRepositoryData)

	oauth2Middleware := newOAuth2Middleware(logger, oauth2Cfg)
	requestLoggingMiddleware := newRequestLoggingMiddleware(logger)
	return requestLoggingMiddleware.wrap(oauth2Middleware.wrap(mux))
}

func (handler Handler) handleHealth(responseWriter http.ResponseWriter, request *http.Request) {
	health := handler.healthUseCase.CurrentStatus(request.Context())
	handler.writeJSON(responseWriter, http.StatusOK, health)
}

func (handler Handler) handleHello(responseWriter http.ResponseWriter, request *http.Request) {
	name := request.URL.Query().Get("name")
	greeting := handler.greetingUseCase.BuildGreeting(request.Context(), name)
	handler.writeJSON(responseWriter, http.StatusOK, greeting)
}

func (handler Handler) handleRepositoryData(responseWriter http.ResponseWriter, request *http.Request) {
	items, err := handler.repositoryUseCase.ListRepositoryItems(request.Context())
	if err != nil {
		handler.logger.Error("failed to list repository items", "error", err)
		handler.writeJSON(responseWriter, http.StatusInternalServerError, map[string]string{"error": "repository unavailable"})
		return
	}

	handler.writeJSON(responseWriter, http.StatusOK, items)
}

func (handler Handler) writeJSON(responseWriter http.ResponseWriter, statusCode int, payload any) {
	responseWriter.Header().Set("Content-Type", "application/json")
	responseWriter.WriteHeader(statusCode)

	if err := json.NewEncoder(responseWriter).Encode(payload); err != nil {
		handler.logger.Error("failed to encode http response", "error", err)
	}
}
