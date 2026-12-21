package post_id_comments_routes_group

import "github.com/gin-gonic/gin"

func GetPostIdCommentsR(r *gin.RouterGroup) {
	var postIdCommentsRG = r.Group("/comments")
	postIdCommentsRG.GET("", listComments)
}
