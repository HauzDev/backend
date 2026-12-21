package organizations_routes_group

import (
	"github.com/gin-gonic/gin"
	id_routes_group "hauz.dev/api/routes/organizations/id"
)

func GetOrganizationsR(r *gin.RouterGroup) {
	organizationsRG := r.Group("/organizations")
	organizationsRG.GET("", list)
	organizationsRG.POST("", create)
	organizationsRG.GET("/audit-logs", auditLogs)
	organizationsRG.GET("/requests", listRequests)
	organizationsRG.GET("/invites", listInvites)
	id_routes_group.GetOrganizationsIDR(organizationsRG)
}
