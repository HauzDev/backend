package user_routes_group

import (
	"github.com/gin-gonic/gin"

	account "hauz.dev/api/routes/user/account"
	me "hauz.dev/api/routes/user/me"
	profile "hauz.dev/api/routes/user/profile"
	sessions "hauz.dev/api/routes/user/sessions"
)

func UserR(r *gin.RouterGroup) {
	var userRoutes = r.Group("/user")
	account.UserAccountR(userRoutes)
	profile.ProfileR(userRoutes)
	sessions.Register(userRoutes)
	me.MeR(userRoutes)
}
