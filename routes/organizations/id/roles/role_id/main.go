package organizations_id_roles_role_id_routes_group

import "github.com/gin-gonic/gin"

func RoleIDR(r *gin.RouterGroup) {
	g := r.Group("/:role_id")
	g.PATCH("", patchRole)
	g.GET("/access", getRoleAccess)
	g.PUT("/access", setRoleAccess)
}
