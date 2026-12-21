package oauth2_routes_group

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// corsPath: rotas que apps chamam de outra origem e que nunca olham o cookie de sessão.
// authorize e apps ficam de fora, assim como o resto da API.
func corsPath(path string) bool {
	switch path {
	case "/.well-known/oauth-authorization-server",
		"/api/v1/oauth2/token", "/api/v1/oauth2/revoke", "/api/v1/oauth2/userinfo", "/api/v1/oauth2/communities":
		return true
	}
	return strings.HasPrefix(path, "/api/v1/oauth2/communities/")
}

// CORS libera qualquer origem nessas rotas, sem Allow-Credentials: o navegador não envia nem
// entrega respostas de requisições com cookie. Registre no engine, antes das rotas, para responder
// o preflight (não há rota OPTIONS) e para o erro de ratelimit também chegar ao app.
func CORS(c *gin.Context) {
	if !corsPath(c.Request.URL.Path) {
		return
	}
	c.Header("Access-Control-Allow-Origin", "*")
	c.Header("Access-Control-Expose-Headers", "WWW-Authenticate, Retry-After")
	if c.Request.Method == http.MethodOptions {
		c.Header("Access-Control-Allow-Methods", "GET, POST")
		c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type")
		c.Header("Access-Control-Max-Age", "600")
		c.AbortWithStatus(http.StatusNoContent)
	}
}
