package moderation_users_username_beta_flags_routes_group

import (
	"github.com/gin-gonic/gin"
)

func BetaFlagsR(r *gin.RouterGroup) {
	g := r.Group("/beta-flags")
	g.GET("", listUserBetaFlags)
	g.PUT("/:flag", grantBetaFlag)
	g.DELETE("/:flag", revokeBetaFlag)
}
