package user_account_email

import "github.com/gin-gonic/gin"

func EmailR(r *gin.RouterGroup) {
	g := r.Group("/email")
	g.POST("/verify", verifyEmail)
	g.POST("/resend", resendEmail)
}
