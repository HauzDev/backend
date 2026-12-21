package profiles_route_group

import (
	"github.com/gin-gonic/gin"

	profiles_username_route_group "hauz.dev/api/routes/profiles/username"
)

func ProfilesR(r *gin.RouterGroup) {
	var profileRG = r.Group("/profiles")
	profiles_username_route_group.ProfilesUsernameR(profileRG)
}
