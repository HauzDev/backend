package communities_name_members_username_routes_group

import "github.com/gin-gonic/gin"

func MembersUsernameR(r *gin.RouterGroup) {
	g := r.Group("/:username")
	g.POST("/roles", addMemberRole)
	g.DELETE("/roles", removeMemberRole)
}
