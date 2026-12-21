package communities_name_mod_post_id_routes_group

import "github.com/gin-gonic/gin"

func PostIDR(r *gin.RouterGroup) {
	g := r.Group("/:id")
	g.DELETE("", hidePost)
	g.POST("/restore", restorePost)
}
