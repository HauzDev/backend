package routes

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// Rotas (caminho sem /api/v1) que um app não usa, qualquer que seja o método: respondem 403.
var appBlockedPrefixes = []string{
	"/organizations",
	"/moderation",
	"/oauth2",
	"/user/account",
	"/user/sessions",
	"/user/profile/affiliation",
	"/user/profile/verification",
	"/user/profile/username",
	"/user/profile/github-integration",
	"/user/me/invites",
	"/user/me/email",
	"/user/me/password",
	"/user/me/trusted-domains",
	"/user/me/apps",
	"/user/me/terms",
	"/user/me/otp", // segundo fator é de pessoa
	"/user/me/passkey",
	"/webhooks",
	"/captcha",
	"/telemetry", // telemetria de uso é de pessoa no app/site
}

// Rotas bloqueadas só no método indicado.
var appBlockedRoutes = map[string]bool{
	"POST /user/profile":                     true, // criar perfil: o do app já nasce com ele
	"DELETE /user/me":                        true,
	"POST /communities/:name":                true, // criar comunidade
	"POST /communities/:name/join":           true, // só entra quando uma comunidade o instala
	"POST /communities/:name/transfer":       true, // app não é dono de comunidade
	"POST /profiles/:username/follow":        true, // app não segue ninguém (mas pode ser seguido)
	"DELETE /profiles/:username/follow":      true,
	"POST /profiles/:username/best-friend":   true,
	"DELETE /profiles/:username/best-friend": true,
}

// restrictApps devolve 403 para um app (token "App ...") nas rotas que só pessoas usam. A gestão de apps
// (/apps, /organizations/:id/apps) também é só de pessoas; o app só abre o gateway e lê perfis de apps.
func restrictApps(c *gin.Context) {
	if extra.AppTokenByCtx(c) == nil {
		c.Next()
		return
	}
	path := strings.TrimPrefix(c.FullPath(), "/api/v1")
	if path == "/apps/gateway" || (c.Request.Method == http.MethodGet && (path == "/apps/:id" || path == "/apps/by-username/:username")) {
		c.Next()
		return
	}
	blocked := appBlockedRoutes[c.Request.Method+" "+path] || path == "/apps" || strings.HasPrefix(path, "/apps/")
	for _, p := range appBlockedPrefixes {
		if path == p || strings.HasPrefix(path, p+"/") {
			blocked = true
		}
	}
	if blocked {
		shared.Fail(c, http.StatusForbidden, api_errors.Forbidden)
		c.Abort()
		return
	}
	c.Next()
}
