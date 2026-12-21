package routes

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"hauz.dev/api/extra"
)

func TestCheckOrigin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("DOMAIN", "hauz.test")
	t.Setenv("WEBAUTHN_ORIGINS", "https://app.hauz.test/")
	previous := extra.IsProduction
	extra.IsProduction = true
	t.Cleanup(func() { extra.IsProduction = previous })

	r := gin.New()
	r.Use(checkOrigin)
	ok := func(c *gin.Context) { c.Status(204) }
	for _, path := range []string{"/x", "/api/v1/oauth2/token"} {
		r.POST(path, ok)
		r.GET(path, ok)
	}
	for _, c := range []struct {
		method, path, origin, fetchSite string
		status                          int
	}{
		{"POST", "/x", "", "", 204},
		{"POST", "/x", "https://hauz.test", "", 204},
		{"POST", "/x", "https://app.hauz.test", "same-site", 204},
		{"POST", "/x", "https://api.interna", "same-origin", 204},
		{"POST", "/x", "https://blog.hauz.test", "same-site", 403},
		{"POST", "/x", "https://atacante.dev", "cross-site", 403},
		{"POST", "/x", "null", "", 403},
		{"GET", "/x", "https://atacante.dev", "cross-site", 204},
		{"POST", "/api/v1/oauth2/token", "https://app.exemplo.dev", "cross-site", 204},
	} {
		req := httptest.NewRequest(c.method, c.path, nil)
		if c.origin != "" {
			req.Header.Set("Origin", c.origin)
		}
		if c.fetchSite != "" {
			req.Header.Set("Sec-Fetch-Site", c.fetchSite)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != c.status {
			t.Error(c.method, c.path, c.origin, c.fetchSite, "->", w.Code)
		}
	}
}
