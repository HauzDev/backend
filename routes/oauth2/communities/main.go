package oauth2_communities_routes_group

import (
	"github.com/gin-gonic/gin"

	oauth2_communities_name "hauz.dev/api/routes/oauth2/communities/name"
)

func CommunitiesR(r *gin.RouterGroup) {
	g := r.Group("/communities")
	g.GET("", communities)
	oauth2_communities_name.CommunitiesNameR(g)
}
