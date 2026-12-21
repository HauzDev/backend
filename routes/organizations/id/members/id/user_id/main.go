package organizations_id_members_id_user_id_routes_group

import "github.com/gin-gonic/gin"

func UserIDR(r *gin.RouterGroup) {
	g := r.Group("/:user_id")
	g.POST("", invite)
	g.DELETE("", removeMember)
	g.GET("/communities", getCommunitiesAccess)
	g.PUT("/communities", setCommunitiesAccess)
	g.GET("/access", getAccess)
	g.PUT("/access", setAccess)
}
