package moderation_apps_id_routes_group

import (
	"github.com/gin-gonic/gin"
)

func AppsIDR(r *gin.RouterGroup) {
	g := r.Group("/:id")
	g.PUT("/verification", grantAppVerification)
	g.DELETE("/verification", revokeAppVerification)
}
