package moderation_users_username_routes_group

import (
	"github.com/gin-gonic/gin"
	beta_flags "hauz.dev/api/routes/moderation/users/username/beta-flags"
	invites "hauz.dev/api/routes/moderation/users/username/invites"
	punishments "hauz.dev/api/routes/moderation/users/username/punishments"
)

func GetModerationUsersUsernameR(r *gin.RouterGroup) {
	g := r.Group("/:username")
	g.GET("", get)
	g.DELETE("/sessions", sessions)
	g.DELETE("/otp", otp)
	g.PUT("/role", setRole)
	punishments.PunishmentsR(g)
	invites.InvitesR(g)
	beta_flags.BetaFlagsR(g)
}
