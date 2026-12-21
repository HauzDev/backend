package moderation_users_routes_group

import (
	"github.com/gin-gonic/gin"

	moderation_users_username_routes_group "hauz.dev/api/routes/moderation/users/username"
)

// GetModerationUsersR registra /moderation/users e o que há abaixo.
func GetModerationUsersR(r *gin.RouterGroup) {
	g := r.Group("/users")
	g.GET("", list)
	moderation_users_username_routes_group.GetModerationUsersUsernameR(g)
}
