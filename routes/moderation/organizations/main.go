package moderation_organizations_routes_group

import (
	"github.com/gin-gonic/gin"
	moderation_organizations_id "hauz.dev/api/routes/moderation/organizations/id"
)

func OrganizationsR(r *gin.RouterGroup) {
	g := r.Group("/organizations")
	g.GET("", listOrganizations)
	moderation_organizations_id.OrganizationsIDR(g)
}
