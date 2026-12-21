package communities_name_channels_routes_group

import (
	"github.com/gin-gonic/gin"

	channels_id "hauz.dev/api/routes/communities/name/channels/id"
)

func GetCommunitiesNameChannelsR(r *gin.RouterGroup) {
	var communitiesNameChannelsRG = r.Group("/channels")
	communitiesNameChannelsRG.GET("", listChannels)
	communitiesNameChannelsRG.POST("", createChannel)
	communitiesNameChannelsRG.PATCH("", moveChannel)
	channels_id.ChannelsIDR(communitiesNameChannelsRG)
}
