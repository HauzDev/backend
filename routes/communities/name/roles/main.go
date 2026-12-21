package communities_name_roles_routes_group

import "github.com/gin-gonic/gin"

func GetCommunitiesNameRolesR(r *gin.RouterGroup) {
	var communitiesNameMembersRG = r.Group("/roles")
	communitiesNameMembersRG.GET("", listRoles)
	communitiesNameMembersRG.POST("", createRole)
	communitiesNameMembersRG.PATCH("/:id", updateRole)
	communitiesNameMembersRG.DELETE("/:id", deleteRole)
}
