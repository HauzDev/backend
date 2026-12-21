package communities_name_members_routes_group

import (
	"github.com/gin-gonic/gin"

	members_username "hauz.dev/api/routes/communities/name/members/username"
)

func GetCommunitiesNameMembersR(r *gin.RouterGroup) {
	var communitiesNameMembersRG = r.Group("/members")
	communitiesNameMembersRG.GET("", listMembers)
	members_username.MembersUsernameR(communitiesNameMembersRG)
}
