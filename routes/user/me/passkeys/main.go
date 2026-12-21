package user_me_passkeys

import "github.com/gin-gonic/gin"

const (
	passkeyNotFound      = 1001
	passkeyInvalidReq    = 1001
	passkeyInvalidCred   = 1002
	passkeyInvalidName   = 1003
	passkeyLimit         = 1004
	passkeyWrongPassword = 1005
	maxPasskeys          = 20
)

func PasskeysR(me *gin.RouterGroup) {
	g := me.Group("/passkeys")
	g.GET("", listPasskeys)
	g.POST("", createPasskey)
	g.DELETE("/:id", deletePasskey)
}
