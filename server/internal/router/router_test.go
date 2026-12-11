package router_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"preflight-check/server/internal/router"
)

func TestHealth(t *testing.T) {
	t.Parallel()

	_, handler := router.New(slog.New(slog.DiscardHandler), "test-token")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/health", nil))

	require.Equal(t, http.StatusOK, response.Code, "GET /health must succeed")
	require.Equal(t, "ok", response.Body.String(), "GET /health must return ok")
}

func TestHealthWithoutToken(t *testing.T) {
	t.Parallel()

	_, handler := router.New(slog.New(slog.DiscardHandler), "")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/health", nil))

	require.Equal(t, http.StatusOK, response.Code, "GET /health must succeed without a token")
	require.Equal(t, "ok", response.Body.String(), "GET /health must return ok")
}

var protectedRequests = []struct {
	name          string
	path          string
	authorization string
	status        int
	noToken       bool
}{
	{name: "correct token", path: "/feature", authorization: "Bearer test-token", status: http.StatusOK},
	{name: "mixed-case scheme", path: "/feature", authorization: "bEaReR test-token", status: http.StatusOK},
	{name: "missing header", path: "/feature", status: http.StatusUnauthorized},
	{name: "empty bearer token", path: "/feature", authorization: "Bearer ", status: http.StatusUnauthorized},
	{name: "no configured token and no header", path: "/feature", status: http.StatusServiceUnavailable, noToken: true},
	{name: "no configured token and empty bearer token", path: "/feature", authorization: "Bearer ", status: http.StatusServiceUnavailable, noToken: true},
	{name: "no configured token and non-GET health", path: "/health", status: http.StatusServiceUnavailable, noToken: true},
	{name: "wrong token", path: "/feature", authorization: "Bearer bad-token", status: http.StatusUnauthorized},
	{name: "wrong scheme", path: "/feature", authorization: "Basic test-token", status: http.StatusUnauthorized},
	{name: "unregistered path", path: "/judge", status: http.StatusUnauthorized},
	{name: "non-GET health", path: "/health", status: http.StatusUnauthorized},
	{name: "unclean path", path: "/./feature", status: http.StatusUnauthorized},
}

func TestProtectedRoutes(t *testing.T) {
	t.Parallel()

	for _, test := range protectedRequests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			token := "test-token"
			if test.noToken {
				token = ""
			}
			mux, handler := router.New(slog.New(slog.DiscardHandler), token)
			called := false
			mux.HandleFunc("POST /feature", func(writer http.ResponseWriter, _ *http.Request) {
				called = true
				writer.WriteHeader(http.StatusOK)
			})
			request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, test.path, nil)
			if test.authorization != "" {
				request.Header.Set("Authorization", test.authorization)
			}
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			require.Equal(t, test.status, response.Code, "return the expected HTTP status")
			require.Equal(t, test.status == http.StatusOK, called, "run the handler only if the request is authorized")
			if test.status == http.StatusUnauthorized {
				require.Empty(t, response.Body.String(), "do not send a body with the challenge")
				require.Equal(t, "Bearer", response.Header().Get("WWW-Authenticate"), "send a bearer challenge")
			}
		})
	}
}
