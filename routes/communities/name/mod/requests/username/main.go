package communities_name_mod_requests_username_routes_group

import "github.com/gin-gonic/gin"

func RequestsUsernameR(r *gin.RouterGroup) {
	g := r.Group("/:username")
	g.POST("/approve", approveRequest)
	g.POST("/reject", rejectRequest)
}
