package moderation_organizations_id_routes_group

import (
	"github.com/gin-gonic/gin"
)

func OrganizationsIDR(r *gin.RouterGroup) {
	g := r.Group("/:id")
	g.PUT("/suspension", suspendOrganization)
	g.DELETE("/suspension", unsuspendOrganization)
}
