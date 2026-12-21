package profiles_username_follow_requests_route_group

import (
	"github.com/gin-gonic/gin"

	requester "hauz.dev/api/routes/profiles/username/follow-requests/requester"
)

func FollowRequestsR(r *gin.RouterGroup) {
	requester.RequesterR(r.Group("/follow-requests"))
}
