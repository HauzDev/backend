package post_id_routes_group

import (
	"github.com/gin-gonic/gin"

	post_id_comments_routes_group "hauz.dev/api/routes/posts/id/comments"
	post_id_like_routes_group "hauz.dev/api/routes/posts/id/like"
	post_id_polls_routes_group "hauz.dev/api/routes/posts/id/polls"
)

func GetPostIdR(r *gin.RouterGroup) {
	var postIdRG = r.Group("/:id")
	postIdRG.GET("", getPostById)
	postIdRG.PATCH("", patchPost)
	postIdRG.DELETE("", deletePostById)
	postIdRG.POST("/repost", createRepost)
	postIdRG.POST("/quote", createQuote)
	postIdRG.POST("/report", reportPost)
	postIdRG.POST("/seen", markSeen)

	post_id_polls_routes_group.GetPostIdPollsR(postIdRG)
	post_id_comments_routes_group.GetPostIdCommentsR(postIdRG)
	post_id_like_routes_group.GetPostIdLikeR(postIdRG)
}
