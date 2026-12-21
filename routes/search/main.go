package search_routes_group

import "github.com/gin-gonic/gin"

// SearchR registra as buscas. A de comunidades é GET /communities/search.
func SearchR(r *gin.RouterGroup) {
	searchRG := r.Group("/search")
	searchRG.GET("/posts", searchPosts)
	searchRG.GET("/comments", searchComments)
	searchRG.GET("/profiles", searchProfiles)
}
