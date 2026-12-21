package routes

import (
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/gin-gonic/gin"

	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// checkOrigin recusa, em produção, escritas vindas de outro site. O cookie SameSite=Lax já barra
// outros domínios, mas não um subdomínio do mesmo site. Sem o cabeçalho Origin (clientes que não
// são navegador, como o webhook do GitHub) a requisição passa.
func checkOrigin(c *gin.Context) {
	switch c.Request.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return
	}
	origin := c.GetHeader("Origin")
	if !extra.IsProduction || origin == "" {
		return
	}
	// O navegador define Sec-Fetch-Site; uma página não consegue forjá-lo.
	if c.GetHeader("Sec-Fetch-Site") == "same-origin" || allowedOrigin(origin, c.Request.Host) {
		return
	}
	// Rotas OAuth2 chamadas por apps de outras origens: não usam cookie.
	switch c.FullPath() {
	case "/api/v1/oauth2/token", "/api/v1/oauth2/revoke":
		return
	}
	shared.Fail(c, http.StatusForbidden, api_errors.Forbidden)
	c.Abort()
}

// allowedOrigin: a própria API, o DOMAIN ou uma das WEBAUTHN_ORIGINS.
func allowedOrigin(origin, host string) bool {
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" {
		return false
	}
	if strings.EqualFold(u.Host, host) || strings.EqualFold(u.Host, os.Getenv("DOMAIN")) {
		return true
	}
	for _, o := range strings.Split(os.Getenv("WEBAUTHN_ORIGINS"), ",") {
		if strings.EqualFold(strings.TrimRight(strings.TrimSpace(o), "/"), origin) {
			return true
		}
	}
	return false
}
