package moderation_posts_id_routes_group

import (
	"github.com/gin-gonic/gin"
)

func PostsIDR(r *gin.RouterGroup) {
	g := r.Group("/:id")
	g.DELETE("", removePost)
	g.POST("/restore", restorePost)
}
