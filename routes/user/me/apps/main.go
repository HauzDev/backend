package user_me_apps

import "github.com/gin-gonic/gin"

func AppsR(me *gin.RouterGroup) {
	g := me.Group("/apps")
	g.GET("", listAuthorizedApps)
	g.DELETE("/:id", revokeAuthorizedApp)
}
