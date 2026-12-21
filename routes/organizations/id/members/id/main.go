package organizations_id_members_id_routes_group

import (
	"github.com/gin-gonic/gin"

	user_id "hauz.dev/api/routes/organizations/id/members/id/user_id"
)

// MembersIDR monta /members/id/:user_id (por ID da conta; /members/:username é por username).
func MembersIDR(r *gin.RouterGroup) {
	user_id.UserIDR(r.Group("/id"))
}
