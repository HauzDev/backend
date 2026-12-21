package user_me_invites_id

import "github.com/gin-gonic/gin"

func InvitesIDR(r *gin.RouterGroup) {
	g := r.Group("/:id")
	g.POST("/code", createInviteCode)
	g.DELETE("/code", revokeInviteCode)
}
