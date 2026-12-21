package user_account_password

import "github.com/gin-gonic/gin"

func PasswordR(r *gin.RouterGroup) {
	g := r.Group("/password")
	g.POST("/forgot", forgotPassword)
	g.POST("/reset", resetPassword)
}
