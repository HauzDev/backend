package organizations_id_organizations_routes_group

import "github.com/gin-gonic/gin"

// OrganizationsR monta /organizations/:id/organizations: organizações que são membros desta.
func OrganizationsR(r *gin.RouterGroup) {
	g := r.Group("/organizations")
	g.GET("", listMemberOrganizations)
	g.POST("/:username", inviteOrganization)
	g.DELETE("/:username", removeOrganization)
}
