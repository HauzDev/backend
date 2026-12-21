package moderation_communities_name_routes_group

import (
	"github.com/gin-gonic/gin"
)

func CommunitiesNameR(r *gin.RouterGroup) {
	g := r.Group("/:name")
	g.DELETE("", removeCommunity)
	g.PUT("/suspension", suspendCommunity)
	g.DELETE("/suspension", unsuspendCommunity)
	g.PUT("/verification", grantCommunityVerification)
	g.DELETE("/verification", revokeCommunityVerification)
}
