package moderation_profiles_username_routes_group

import (
	"github.com/gin-gonic/gin"
)

func ProfilesUsernameR(r *gin.RouterGroup) {
	g := r.Group("/:username")
	g.PUT("/verification", grantVerification)
	g.DELETE("/verification", revokeVerification)
}
