package moderation_organization_requests_routes_group

import (
	"github.com/gin-gonic/gin"
)

func OrganizationRequestsR(r *gin.RouterGroup) {
	g := r.Group("/organization-requests")
	g.GET("", listOrganizationRequests)
	g.PATCH("/:id", reviewOrganizationRequest)
}
