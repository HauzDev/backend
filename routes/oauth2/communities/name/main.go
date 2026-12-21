package oauth2_communities_name_routes_group

import (
	"github.com/gin-gonic/gin"

	oauth2_communities_name_channels "hauz.dev/api/routes/oauth2/communities/name/channels"
)

func CommunitiesNameR(r *gin.RouterGroup) {
	oauth2_communities_name_channels.ChannelsR(r.Group("/:name"))
}
