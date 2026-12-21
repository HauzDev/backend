package user_account_login_passkey

import "github.com/gin-gonic/gin"

func PasskeyR(r *gin.RouterGroup) {
	g := r.Group("/passkey")
	g.POST("/begin", passkeyLoginBegin)
	g.POST("/finish", passkeyLoginFinish)
}
