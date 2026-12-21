package webhooks_routes_group

import "github.com/gin-gonic/gin"

func WebhooksR(r *gin.RouterGroup) {
	g := r.Group("/webhooks")
	g.POST("/resend", resendWebhook)
}
