// Package router serves public health checks and protects feature routes.
package router

import (
	"crypto/sha256"
	"crypto/subtle"
	"io"
	"log/slog"
	"net/http"
	"strings"
)

const (
	bearerScheme = "Bearer"
	errorKey     = "error"
)

// New returns a mux for feature registration and the handler to serve.
func New(logger *slog.Logger, token string) (*http.ServeMux, http.Handler) {
	protected := http.NewServeMux()
	expected := sha256.Sum256([]byte(token))
	return protected, http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method == http.MethodGet && request.URL.Path == "/health" {
			writer.Header().Set("Content-Type", "text/plain; charset=utf-8")
			if _, err := io.WriteString(writer, "ok"); err != nil {
				logger.ErrorContext(request.Context(), "write health response", slog.Any(errorKey, err))
			}
			return
		}
		if token == "" {
			writer.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		if !hasToken(request.Header.Get("Authorization"), expected) {
			writer.Header().Set("WWW-Authenticate", bearerScheme)
			writer.WriteHeader(http.StatusUnauthorized)
			return
		}
		protected.ServeHTTP(writer, request)
	})
}

func hasToken(authorization string, expected [sha256.Size]byte) bool {
	scheme, token, found := strings.Cut(authorization, " ")
	if !found || token == "" || !strings.EqualFold(scheme, bearerScheme) {
		return false
	}
	presented := sha256.Sum256([]byte(token))
	return subtle.ConstantTimeCompare(presented[:], expected[:]) == 1
}
