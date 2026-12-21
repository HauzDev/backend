package user_me_passkey

import "github.com/gin-gonic/gin"

// PasskeyR monta /me/passkey (singular): confirmação por passkey de uma ação pendente.
func PasskeyR(me *gin.RouterGroup) {
	g := me.Group("/passkey")
	g.POST("/verify", verifyPasskey)
}
