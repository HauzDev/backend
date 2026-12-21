package communities_name_mod_user_routes_group

import (
	"github.com/gin-gonic/gin"

	user_username "hauz.dev/api/routes/communities/name/mod/user/username"
)

func GetCommunitiesNameModUserR(r *gin.RouterGroup) {
	user_username.UserUsernameR(r.Group("/user"))
}
