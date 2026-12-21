package user_account_login

import (
	"github.com/gin-gonic/gin"

	user_account_login_passkey "hauz.dev/api/routes/user/account/login/passkey"
)

func LoginR(r *gin.RouterGroup) {
	g := r.Group("/login")
	g.POST("", accountLogin)
	user_account_login_passkey.PasskeyR(g)
}
