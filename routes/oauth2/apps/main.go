package oauth2_apps_routes_group

import (
	"github.com/gin-gonic/gin"

	oauth2_apps_id "hauz.dev/api/routes/oauth2/apps/id"
)

func AppsR(r *gin.RouterGroup) {
	g := r.Group("/apps")
	g.POST("", createApp)
	g.GET("", listApps)
	oauth2_apps_id.AppsIDR(g)
}
