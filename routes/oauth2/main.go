package oauth2_routes_group

import (
	"github.com/gin-gonic/gin"
	oauth2_apps "hauz.dev/api/routes/oauth2/apps"
	oauth2_communities "hauz.dev/api/routes/oauth2/communities"
	oauth2_well_known "hauz.dev/api/routes/oauth2/well-known"
)

// Register monta as rotas abaixo de /v1.
func Register(r *gin.RouterGroup) {
	g := r.Group("/oauth2")

	// Desenvolvedor (cookie de sessão).
	oauth2_apps.AppsR(g)

	// Consentimento (cookie de sessão).
	g.GET("/authorize", getAuthorize)
	g.POST("/authorize", postAuthorize)

	// Chamadas pelo app.
	g.POST("/token", token)
	g.POST("/revoke", revoke)
	g.GET("/userinfo", userInfo)
	oauth2_communities.CommunitiesR(g)
}

// RegisterWellKnown monta os metadados na raiz, como manda a RFC 8414.
func RegisterWellKnown(r *gin.Engine, middleware ...gin.HandlerFunc) {
	oauth2_well_known.WellKnownR(r.Group("", middleware...))
}
