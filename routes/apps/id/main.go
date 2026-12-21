package apps_id_routes_group

import (
	"github.com/gin-gonic/gin"

	apps_id_whitelist "hauz.dev/api/routes/apps/id/whitelist"
)

func AppsIDR(r *gin.RouterGroup) {
	g := r.Group("/:id")
	g.GET("", getApp)
	g.PATCH("", updateApp)
	g.DELETE("", deleteApp)
	g.PUT("/avatar", putAppAvatar)
	g.PUT("/banner", putAppBanner)
	g.POST("/token", resetToken)
	apps_id_whitelist.WhitelistR(g)
}
