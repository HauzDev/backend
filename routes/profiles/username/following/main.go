package profiles_username_following_route_group

import "github.com/gin-gonic/gin"

func FollowingR(r *gin.RouterGroup) {
	g := r.Group("/following")
	g.GET("", getRelationWithMe)
	g.GET("/:other", getRelationBetween)
}
