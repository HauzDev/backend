package moderation_posts_routes_group

import (
	"github.com/gin-gonic/gin"
	moderation_posts_id "hauz.dev/api/routes/moderation/posts/id"
)

func PostsR(r *gin.RouterGroup) {
	moderation_posts_id.PostsIDR(r.Group("/posts"))
}
