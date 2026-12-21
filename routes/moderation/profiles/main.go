package moderation_profiles_routes_group

import (
	"github.com/gin-gonic/gin"
	moderation_profiles_username "hauz.dev/api/routes/moderation/profiles/username"
)

func ProfilesR(r *gin.RouterGroup) {
	moderation_profiles_username.ProfilesUsernameR(r.Group("/profiles"))
}
