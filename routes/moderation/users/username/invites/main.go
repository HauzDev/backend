package moderation_users_username_invites_routes_group

import (
	"github.com/gin-gonic/gin"
)

func InvitesR(r *gin.RouterGroup) {
	g := r.Group("/invites")
	g.GET("", listUserInvites)
	g.POST("", createUserInvites)
	g.DELETE("/:id", revokeUserInvite)
}
