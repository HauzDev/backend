package oauth2_apps_id_routes_group

import "github.com/gin-gonic/gin"

func AppsIDR(r *gin.RouterGroup) {
	g := r.Group("/:id")
	g.GET("", getApp)
	g.PATCH("", patchApp)
	g.DELETE("", deleteApp)
	g.POST("/secret", rotateSecret)
}
