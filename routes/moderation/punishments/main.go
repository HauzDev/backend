package moderation_punishments_routes_group

import (
	"github.com/gin-gonic/gin"
)

func GetModerationPunishmentsR(r *gin.RouterGroup) {
	g := r.Group("/punishments")
	g.GET("", list)
	g.DELETE("/:id", revokePunishment)
}
