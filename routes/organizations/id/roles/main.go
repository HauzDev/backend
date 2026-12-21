package organizations_id_roles_routes_group

import (
	"github.com/gin-gonic/gin"

	role_id "hauz.dev/api/routes/organizations/id/roles/role_id"
)

func GetOrganizationsIDRolesR(r *gin.RouterGroup) {
	rolesRG := r.Group("/roles")
	rolesRG.POST("", createRole)
	role_id.RoleIDR(rolesRG)
}
