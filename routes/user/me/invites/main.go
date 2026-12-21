package user_me_invites

import (
	"github.com/gin-gonic/gin"

	user_me_invites_id "hauz.dev/api/routes/user/me/invites/id"
)

func InvitesR(me *gin.RouterGroup) {
	g := me.Group("/invites")
	g.GET("", listInvites)
	user_me_invites_id.InvitesIDR(g)
}
