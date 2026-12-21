package post_id_like_routes_group

import "github.com/gin-gonic/gin"

func GetPostIdLikeR(r *gin.RouterGroup) {
	var postIdLikeRG = r.Group("/like")
	postIdLikeRG.POST("", likePost)
	postIdLikeRG.PATCH("", changeLikePost)
	postIdLikeRG.DELETE("", unlikePost)
}
