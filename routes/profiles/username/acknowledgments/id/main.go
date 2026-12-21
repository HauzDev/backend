package profiles_username_acknowledgments_id_route_group

import "github.com/gin-gonic/gin"

func AcknowledgmentsIDR(r *gin.RouterGroup) {
	g := r.Group("/:id")
	g.POST("/comment", commentAcknowledgment)
}
