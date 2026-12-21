package communities_routes_group

import (
	"github.com/gin-gonic/gin"

	communities_name_routes_group "hauz.dev/api/routes/communities/name"
)

func GetCommunitiesR(r *gin.RouterGroup) {
	var communitiesRG = r.Group("/communities")
	communitiesRG.GET("", getMyCommunities)
	communitiesRG.PATCH("", moveMyCommunity)
	communitiesRG.GET("/search", searchCommunities)

	communities_name_routes_group.GetCommunitiesNameR(communitiesRG)

}
