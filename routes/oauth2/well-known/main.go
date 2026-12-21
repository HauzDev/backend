package oauth2_well_known_routes_group

import "github.com/gin-gonic/gin"

// Fica na raiz do site, fora de /api, como manda a RFC 8414.
func WellKnownR(r *gin.RouterGroup) {
	g := r.Group("/.well-known")
	g.GET("/oauth-authorization-server", metadata)
}
