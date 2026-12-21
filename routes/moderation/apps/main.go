package moderation_apps_routes_group

import (
	"github.com/gin-gonic/gin"
	moderation_apps_id "hauz.dev/api/routes/moderation/apps/id"
)

func AppsR(r *gin.RouterGroup) {
	moderation_apps_id.AppsIDR(r.Group("/apps"))
}
