package captcha_routes_group

import "github.com/gin-gonic/gin"

func CaptchaR(r *gin.RouterGroup) {
	g := r.Group("/captcha")
	g.POST("/verify", verifyCaptcha)
}
