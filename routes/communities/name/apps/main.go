package communities_name_apps_routes_group

import "github.com/gin-gonic/gin"

func GetCommunitiesNameAppsR(r *gin.RouterGroup) {
	g := r.Group("/apps")
	g.GET("", listApps)
	g.POST("/:id", installApp)
	g.DELETE("/:id", uninstallApp)
}
