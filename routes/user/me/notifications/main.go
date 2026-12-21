package user_me_notifications

import "github.com/gin-gonic/gin"

func NotificationsR(me *gin.RouterGroup) {
	g := me.Group("/notifications")
	g.GET("", listNotifications)
	g.PATCH("", patchNotificationSettings)
	g.POST("/read", readNotifications)
	g.DELETE("/read", clearReadNotifications)
	g.GET("/ws", notificationsSocket)
}
