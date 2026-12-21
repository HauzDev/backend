package communities_name_channels_id_routes_group

import "github.com/gin-gonic/gin"

func ChannelsIDR(r *gin.RouterGroup) {
	g := r.Group("/:id")
	g.GET("", getChannel)
	g.PATCH("", updateChannel)
	g.DELETE("", deleteChannel)
	g.GET("/feed", getChannelFeed)
	g.GET("/permissions", listChannelPermissions)
	g.PATCH("/permissions", updateChannelPermissions)
	g.POST("/seen", seenChannel)
}
