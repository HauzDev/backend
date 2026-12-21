package oauth2_communities_name_channels_routes_group

import (
	"github.com/gin-gonic/gin"

	oauth2_communities_name_channels_id "hauz.dev/api/routes/oauth2/communities/name/channels/id"
)

func ChannelsR(r *gin.RouterGroup) {
	oauth2_communities_name_channels_id.ChannelsIDR(r.Group("/channels"))
}
