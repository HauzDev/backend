package moderation_communities_routes_group

import (
	"github.com/gin-gonic/gin"
	moderation_communities_name "hauz.dev/api/routes/moderation/communities/name"
)

func CommunitiesR(r *gin.RouterGroup) {
	g := r.Group("/communities")
	g.GET("", listCommunities)
	moderation_communities_name.CommunitiesNameR(g)
}
