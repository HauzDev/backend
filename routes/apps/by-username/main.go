package apps_by_username_routes_group

import "github.com/gin-gonic/gin"

func ByUsernameR(r *gin.RouterGroup) {
	g := r.Group("/by-username")
	g.GET("/:username", getAppByUsername)
}
