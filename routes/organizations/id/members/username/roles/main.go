package organizations_id_members_username_roles_routes_group

import "github.com/gin-gonic/gin"

func GetOrganizationsIDMembersUsernameRolesR(r *gin.RouterGroup) {
	rolesRG := r.Group("/roles")
	rolesRG.POST("/:role_id", addRole)
	rolesRG.DELETE("/:role_id", dropRole)
}
