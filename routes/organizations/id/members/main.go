package organizations_id_members_routes_group

import (
	"github.com/gin-gonic/gin"

	members_id "hauz.dev/api/routes/organizations/id/members/id"
	members_username "hauz.dev/api/routes/organizations/id/members/username"
)

func GetOrganizationsIDMembersR(r *gin.RouterGroup) {
	membersRG := r.Group("/members")
	membersRG.GET("", listMembers)
	members_id.MembersIDR(membersRG)
	members_username.MembersUsernameR(membersRG)
}
