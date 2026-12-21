package moderation_users_username_punishments_routes_group

import (
	"github.com/gin-gonic/gin"
)

func PunishmentsR(r *gin.RouterGroup) {
	g := r.Group("/punishments")
	g.POST("", punish)
	g.GET("", listPunishments)
}
