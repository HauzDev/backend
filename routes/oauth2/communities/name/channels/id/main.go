package oauth2_communities_name_channels_id_routes_group

import "github.com/gin-gonic/gin"

func ChannelsIDR(r *gin.RouterGroup) {
	g := r.Group("/:id")
	g.GET("/posts", channelPosts)
}
