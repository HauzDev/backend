package user_account_platform

import "github.com/gin-gonic/gin"

// PlatformR monta /account/:platform/login (login social).
func PlatformR(r *gin.RouterGroup) {
	g := r.Group("/:platform")
	g.GET("/login", oauthLogin)
}
