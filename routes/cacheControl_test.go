package routes_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCacheControlDefault(t *testing.T) {
	setup(t)
	for _, req := range []*http.Request{
		httptest.NewRequest(http.MethodGet, "/api/v1/user/me", nil),                         // 401
		httptest.NewRequest(http.MethodGet, "/api/v1/nao-existe", nil),                      // 404
		httptest.NewRequest(http.MethodOptions, "/api/v1/oauth2/token", nil),                // preflight
		httptest.NewRequest(http.MethodGet, "/.well-known/oauth-authorization-server", nil), // fora de /api
	} {
		w := httptest.NewRecorder()
		engine.ServeHTTP(w, req)
		if got := w.Header().Get("Cache-Control"); got != "private, no-store" {
			t.Errorf("%s %s (%d): Cache-Control = %q", req.Method, req.URL.Path, w.Code, got)
		}
	}
}
