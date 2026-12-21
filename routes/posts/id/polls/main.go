package post_id_polls_routes_group

import (
	"github.com/gin-gonic/gin"

	post_id_polls_fragment_id_routes_group "hauz.dev/api/routes/posts/id/polls/fragment-id"
)

func GetPostIdPollsR(r *gin.RouterGroup) {
	post_id_polls_fragment_id_routes_group.GetPostIdPollsFragmentR(r.Group("/polls"))
}
