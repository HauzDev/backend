package media_key_routes_group

import "github.com/gin-gonic/gin"

func KeyR(r *gin.RouterGroup) {
	g := r.Group("/:key")
	g.GET("/:file", getFile)
}
