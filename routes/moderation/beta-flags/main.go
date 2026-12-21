package moderation_beta_flags_routes_group

import (
	"github.com/gin-gonic/gin"
)

func BetaFlagsR(r *gin.RouterGroup) {
	g := r.Group("/beta-flags")
	g.GET("", listBetaFlags)
	g.PUT("/:flag", grantBetaFlagToAll)
	g.DELETE("/:flag", revokeBetaFlagFromAll)
}
