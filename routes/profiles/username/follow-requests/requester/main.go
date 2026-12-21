package profiles_username_follow_requests_requester_route_group

import "github.com/gin-gonic/gin"

func RequesterR(r *gin.RouterGroup) {
	g := r.Group("/:requester")
	g.DELETE("", rejectFollowRequest)
	g.POST("/accept", acceptFollowRequest)
}
