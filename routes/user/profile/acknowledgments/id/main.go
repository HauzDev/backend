package user_profile_acknowledgments_id

import "github.com/gin-gonic/gin"

func AcknowledgmentsIDR(r *gin.RouterGroup) {
	g := r.Group("/:id")
	g.DELETE("", deleteAcknowledgment)
	g.PATCH("/approve", approveAcknowledgment)
	g.PATCH("/unapprove", unapproveAcknowledgment)
}
