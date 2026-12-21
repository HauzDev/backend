package organizations_id_routes_group

import (
	"github.com/gin-gonic/gin"

	organizations_id_memberships_routes_group "hauz.dev/api/routes/organizations/id/memberships"
	organizations_id_organizations_routes_group "hauz.dev/api/routes/organizations/id/organizations"

	organizations_id_apps_routes_group "hauz.dev/api/routes/organizations/id/apps"

	organizations_id_members_routes_group "hauz.dev/api/routes/organizations/id/members"
	organizations_id_roles_routes_group "hauz.dev/api/routes/organizations/id/roles"
)

func GetOrganizationsIDR(r *gin.RouterGroup) {
	organizationIDRG := r.Group("/:id")
	organizationIDRG.GET("", get)
	organizationIDRG.DELETE("", remove)
	organizations_id_organizations_routes_group.OrganizationsR(organizationIDRG)
	organizations_id_memberships_routes_group.MembershipsR(organizationIDRG)
	organizations_id_apps_routes_group.OrganizationsIDAppsR(organizationIDRG)
	organizations_id_members_routes_group.GetOrganizationsIDMembersR(organizationIDRG)
	organizations_id_roles_routes_group.GetOrganizationsIDRolesR(organizationIDRG)
}
