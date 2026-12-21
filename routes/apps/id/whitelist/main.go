package apps_id_whitelist_routes_group

import "github.com/gin-gonic/gin"

func WhitelistR(r *gin.RouterGroup) {
	g := r.Group("/whitelist")
	g.GET("", listWhitelist)
	g.PUT("/:username", addWhitelist)
	g.DELETE("/:username", removeWhitelist)
}
