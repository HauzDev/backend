package user_me_feed_mutes

import (
	"github.com/gin-gonic/gin"

	user_me_feed_mutes_kind "hauz.dev/api/routes/user/me/feed-mutes/kind"
)

func FeedMutesR(me *gin.RouterGroup) {
	g := me.Group("/feed-mutes")
	g.GET("", listFeedMutes)
	g.PUT("", addFeedMute)
	user_me_feed_mutes_kind.KindR(g)
}
