package user_me_feed_mutes_kind

import "github.com/gin-gonic/gin"

func KindR(r *gin.RouterGroup) {
	g := r.Group("/:kind")
	g.DELETE("/:target", removeFeedMute)
}
