package organizations_id_members_username_routes_group

import (
	"github.com/gin-gonic/gin"

	roles "hauz.dev/api/routes/organizations/id/members/username/roles"
)

func MembersUsernameR(r *gin.RouterGroup) {
	g := r.Group("/:username")
	g.POST("/invite", inviteByUsername)
	roles.GetOrganizationsIDMembersUsernameRolesR(g)
}
