package communities_name_mod_user_username_routes_group

import "github.com/gin-gonic/gin"

func UserUsernameR(r *gin.RouterGroup) {
	g := r.Group("/:username")
	g.POST("/ban", ban)
	g.POST("/unban", unban)
	g.POST("/kick", kick)
	g.POST("/mute", mute)
	g.POST("/unmute", unmute)
}
