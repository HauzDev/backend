package user_account

import (
	"github.com/gin-gonic/gin"

	user_account_email "hauz.dev/api/routes/user/account/email"
	user_account_login "hauz.dev/api/routes/user/account/login"
	user_account_password "hauz.dev/api/routes/user/account/password"
	user_account_platform "hauz.dev/api/routes/user/account/platform"
)

func UserAccountR(r *gin.RouterGroup) {
	var accRG = r.Group("/account")
	accRG.POST("/register", accountRegister)
	accRG.POST("/unsubscribe", unsubscribe)
	accRG.POST("/logout", logout)
	user_account_email.EmailR(accRG)
	user_account_login.LoginR(accRG)
	user_account_platform.PlatformR(accRG)
	user_account_password.PasswordR(accRG)
}
