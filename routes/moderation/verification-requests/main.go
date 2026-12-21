package moderation_verification_requests_routes_group

import (
	"github.com/gin-gonic/gin"
)

func VerificationRequestsR(r *gin.RouterGroup) {
	g := r.Group("/verification-requests")
	g.GET("", listVerificationRequests)
	g.PATCH("/:id", reviewVerificationRequest)
}
