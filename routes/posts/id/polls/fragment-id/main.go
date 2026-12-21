package post_id_polls_fragment_id_routes_group

import "github.com/gin-gonic/gin"

func GetPostIdPollsFragmentR(r *gin.RouterGroup) {
	g := r.Group("/:fragment-id")
	g.POST("/vote", voteInPoll)
	g.GET("/votes", listPollVotes)
}
