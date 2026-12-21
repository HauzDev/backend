package organizations_id_apps_routes_group

import "github.com/gin-gonic/gin"

func OrganizationsIDAppsR(r *gin.RouterGroup) {
	g := r.Group("/apps")
	g.POST("", createApp)
	g.GET("", listOrganizationApps)
}
