package post_routes_group

import (
	"github.com/gin-gonic/gin"

	id "hauz.dev/api/routes/posts/id"
)

func PostsR(r *gin.RouterGroup) {
	var postsRG = r.Group("/posts")
	postsRG.POST("", createPost)
	postsRG.POST("/seen", markSeenBatch)

	id.GetPostIdR(postsRG)
}
