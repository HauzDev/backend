package organizations_id_memberships_routes_group

import "github.com/gin-gonic/gin"

// MembershipsR monta /organizations/:id/memberships: organizações das quais esta é membro.
func MembershipsR(r *gin.RouterGroup) {
	g := r.Group("/memberships")
	g.GET("", listMemberships)
	g.POST("/:username", acceptMembership)
	g.DELETE("/:username", leaveMembership)
}
