package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"time"
)

const requestIDHeader = "X-Request-Id"

type requestIDContextKey struct{}

type requestLoggingMiddleware struct {
	logger *slog.Logger
}

type loggingResponseWriter struct {
	http.ResponseWriter
	statusCode   int
	bytesWritten int
}

func (responseWriter *loggingResponseWriter) WriteHeader(statusCode int) {
	responseWriter.statusCode = statusCode
	responseWriter.ResponseWriter.WriteHeader(statusCode)
}

func (responseWriter *loggingResponseWriter) Write(payload []byte) (int, error) {
	if responseWriter.statusCode == 0 {
		responseWriter.statusCode = http.StatusOK
	}

	numberOfBytes, err := responseWriter.ResponseWriter.Write(payload)
	responseWriter.bytesWritten += numberOfBytes
	return numberOfBytes, err
}

func newRequestLoggingMiddleware(logger *slog.Logger) requestLoggingMiddleware {
	return requestLoggingMiddleware{logger: logger}
}

func (middleware requestLoggingMiddleware) wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
		startTime := time.Now()
		requestID := getOrCreateRequestID(request)
		request = request.WithContext(context.WithValue(request.Context(), requestIDContextKey{}, requestID))
		responseWriter.Header().Set(requestIDHeader, requestID)
		capturedResponseWriter := &loggingResponseWriter{ResponseWriter: responseWriter}

		next.ServeHTTP(capturedResponseWriter, request)

		statusCode := capturedResponseWriter.statusCode
		if statusCode == 0 {
			statusCode = http.StatusOK
		}

		middleware.logger.Info(
			"http request completed",
			"request_id", requestID,
			"method", request.Method,
			"path", request.URL.Path,
			"status", statusCode,
			"duration_ms", time.Since(startTime).Milliseconds(),
			"response_bytes", capturedResponseWriter.bytesWritten,
		)
	})
}

func requestIDFromContext(ctx context.Context) string {
	if requestID, ok := ctx.Value(requestIDContextKey{}).(string); ok {
		return requestID
	}
	return ""
}

func getOrCreateRequestID(request *http.Request) string {
	if requestID := request.Header.Get(requestIDHeader); requestID != "" {
		return requestID
	}

	rawID := make([]byte, 16)
	if _, err := rand.Read(rawID); err != nil {
		return time.Now().UTC().Format("20060102150405.000000000")
	}

	return hex.EncodeToString(rawID)
}
